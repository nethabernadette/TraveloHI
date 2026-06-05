package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/travelohi/services/user/internal/domain"
	pb "github.com/travelohi/services/user/internal/pb/user"
	"github.com/travelohi/services/user/internal/repository"
)

// ---- fakes ----------------------------------------------------------------

type fakeProfiles struct {
	rows map[string]*domain.Profile
}

func newFakeProfiles() *fakeProfiles { return &fakeProfiles{rows: map[string]*domain.Profile{}} }

func (f *fakeProfiles) Create(p *domain.Profile) error {
	f.rows[p.UserID] = p
	return nil
}
func (f *fakeProfiles) FindByID(userID string) (*domain.Profile, error) {
	if p, ok := f.rows[userID]; ok {
		return p, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakeProfiles) Update(p *domain.Profile) error {
	f.rows[p.UserID] = p
	return nil
}
func (f *fakeProfiles) FindByIDs(userIDs []string) ([]domain.Profile, error) {
	var out []domain.Profile
	for _, id := range userIDs {
		if p, ok := f.rows[id]; ok {
			out = append(out, *p)
		}
	}
	return out, nil
}

type fakeMethods struct{ rows []domain.PaymentMethod }

func (f *fakeMethods) Create(ctx context.Context, m *domain.PaymentMethod) error {
	if m.ID == "" {
		m.ID = "pm-" + m.Last4
	}
	f.rows = append(f.rows, *m)
	return nil
}
func (f *fakeMethods) ListByUser(ctx context.Context, uid string) ([]domain.PaymentMethod, error) {
	var out []domain.PaymentMethod
	for _, r := range f.rows {
		if r.UserID == uid {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeMethods) Delete(ctx context.Context, uid, id string) error {
	for i := range f.rows {
		if f.rows[i].UserID == uid && f.rows[i].ID == id {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			return nil
		}
	}
	return repository.ErrNotFound
}

func newSvc(t *testing.T) (*userService, *fakeProfiles, *fakeMethods) {
	t.Helper()
	profs := newFakeProfiles()
	pms := &fakeMethods{}
	svc := NewUserService(Deps{
		Profiles: profs, Methods: pms,
		Cache:  nil, // nil-safe
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).(*userService)
	return svc, profs, pms
}

// ---- profile tests --------------------------------------------------------

func TestCreateProfile_HappyPath(t *testing.T) {
	svc, _, _ := newSvc(t)
	p, err := svc.CreateProfile(context.Background(), &pb.CreateProfileRequest{
		UserId: "u1", Email: "x@y.com",
		FirstName: "Johnny", LastName: "Tester",
		Dob: "1995-01-01", Gender: "male", SubscribedToNewsletter: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID != "u1" || p.FirstName != "Johnny" {
		t.Errorf("profile not persisted correctly: %+v", p)
	}
}

func TestCreateProfile_RejectsBadDOB(t *testing.T) {
	svc, _, _ := newSvc(t)
	_, err := svc.CreateProfile(context.Background(), &pb.CreateProfileRequest{
		UserId: "u1", Dob: "not-a-date",
	})
	if err == nil {
		t.Fatal("expected InvalidArgument on malformed DOB")
	}
}

func TestCreateProfile_IdempotentOnReplay(t *testing.T) {
	svc, profs, _ := newSvc(t)
	in := &pb.CreateProfileRequest{UserId: "u1", FirstName: "Johnny", LastName: "Tester", Dob: "1995-01-01", Gender: "male"}
	if _, err := svc.CreateProfile(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	// Second call with the same user_id should be a no-op return, not a new row.
	if _, err := svc.CreateProfile(context.Background(), in); err != nil {
		t.Fatalf("replay create: %v", err)
	}
	if len(profs.rows) != 1 {
		t.Errorf("expected idempotent re-create, got %d rows", len(profs.rows))
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	svc, _, _ := newSvc(t)
	if _, err := svc.GetProfile(context.Background(), "missing"); err == nil {
		t.Fatal("expected NotFound for unknown user")
	}
}

func TestUpdateProfile_OnlySetsNonEmptyFields(t *testing.T) {
	svc, profs, _ := newSvc(t)
	profs.rows["u1"] = &domain.Profile{UserID: "u1", FirstName: "Old", LastName: "Name", Phone: "+62"}
	updated, err := svc.UpdateProfile(context.Background(), "u1", &pb.UpdateProfileRequest{FirstName: "Johnny"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.FirstName != "Johnny" {
		t.Errorf("FirstName should update, got %q", updated.FirstName)
	}
	if updated.LastName != "Name" {
		t.Errorf("LastName should remain, got %q", updated.LastName)
	}
	if updated.Phone != "+62" {
		t.Errorf("Phone should remain (empty input is treated as 'no change'), got %q", updated.Phone)
	}
}

func TestSetNewsletterSubscription_TogglesAndPersists(t *testing.T) {
	svc, profs, _ := newSvc(t)
	profs.rows["u1"] = &domain.Profile{UserID: "u1", SubscribedToNewsletter: true}
	updated, err := svc.SetNewsletterSubscription(context.Background(), "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SubscribedToNewsletter {
		t.Error("expected SubscribedToNewsletter=false after toggle")
	}
}

// ---- payment-method tests -------------------------------------------------

func TestAddPaymentMethod_ValidatesCardNumber(t *testing.T) {
	svc, _, _ := newSvc(t)
	_, err := svc.AddPaymentMethod(context.Background(), "u1", &pb.AddPaymentMethodRequest{
		CardNumber: "123", HolderName: "X", ExpMonth: 12, ExpYear: 2030, Cvv: "123",
	})
	if err == nil {
		t.Fatal("expected InvalidArgument for short PAN")
	}
}

func TestAddPaymentMethod_RejectsExpiredYear(t *testing.T) {
	svc, _, _ := newSvc(t)
	_, err := svc.AddPaymentMethod(context.Background(), "u1", &pb.AddPaymentMethodRequest{
		CardNumber: "4111111111111111", HolderName: "X", ExpMonth: 12, ExpYear: 2000, Cvv: "123",
	})
	if err == nil {
		t.Fatal("expected card-expired error")
	}
}

func TestAddPaymentMethod_DetectsBrandAndStoresOnlyLast4(t *testing.T) {
	svc, _, pms := newSvc(t)
	m, err := svc.AddPaymentMethod(context.Background(), "u1", &pb.AddPaymentMethodRequest{
		CardNumber: "4111 1111 1111 1111", HolderName: "Johnny Tester", ExpMonth: 12, ExpYear: 2030, Cvv: "123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if m.Brand != "VISA" {
		t.Errorf("brand = %q, want VISA", m.Brand)
	}
	if m.Last4 != "1111" {
		t.Errorf("last4 = %q, want 1111", m.Last4)
	}
	if m.PSPToken == "" || !contains(m.PSPToken, "psp_tok_") {
		t.Errorf("expected psp_tok_ prefix, got %q", m.PSPToken)
	}
	// Critically: no PAN persisted.
	for _, row := range pms.rows {
		if contains(row.PSPToken, "4111") {
			t.Error("PSP token embeds the PAN — PCI scope expansion")
		}
	}
}

func TestListPaymentMethods_ScopedToUser(t *testing.T) {
	svc, _, pms := newSvc(t)
	pms.rows = []domain.PaymentMethod{
		{ID: "pm-1", UserID: "u1", Brand: "VISA", Last4: "4242"},
		{ID: "pm-2", UserID: "u2", Brand: "AMEX", Last4: "0009"},
		{ID: "pm-3", UserID: "u1", Brand: "MASTERCARD", Last4: "8888"},
	}
	out, err := svc.ListPaymentMethods(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Errorf("expected 2 methods for u1, got %d", len(out))
	}
}

func TestRemovePaymentMethod_RequiresOwnership(t *testing.T) {
	svc, _, pms := newSvc(t)
	pms.rows = []domain.PaymentMethod{{ID: "pm-1", UserID: "u1"}}
	// Wrong owner — should fail with NotFound (not silently delete).
	if err := svc.RemovePaymentMethod(context.Background(), "u2", "pm-1"); err == nil {
		t.Fatal("expected NotFound for cross-user delete")
	}
	if len(pms.rows) != 1 {
		t.Errorf("row should remain, got %d", len(pms.rows))
	}
}

// ---- helper ---------------------------------------------------------------

func contains(s, sub string) bool {
	return len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
