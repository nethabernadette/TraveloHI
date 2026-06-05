package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/travelohi/services/user/internal/cache"
	"github.com/travelohi/services/user/internal/domain"
	pb "github.com/travelohi/services/user/internal/pb/user"
	"github.com/travelohi/services/user/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxAvatarBytes        = 2 * 1024 * 1024 // 2 MB upper bound on inline avatars
	avatarContentTypePNG  = "image/png"
	avatarContentTypeJPEG = "image/jpeg"
	avatarContentTypeWebP = "image/webp"
)

var allowedAvatarTypes = map[string]struct{}{
	avatarContentTypePNG:  {},
	avatarContentTypeJPEG: {},
	avatarContentTypeWebP: {},
}

// decodeAvatarDataURL parses "data:<mime>;base64,<payload>" into raw bytes
// + content type. Enforces the type allowlist + the 2 MB size cap. Returns a
// caller-friendly error on every rejection so the gRPC layer can map it to
// codes.InvalidArgument with a useful message.
func decodeAvatarDataURL(dataURL string) ([]byte, string, error) {
	const prefix = "data:"
	if !strings.HasPrefix(dataURL, prefix) {
		return nil, "", fmt.Errorf("not a data URL")
	}
	rest := dataURL[len(prefix):]
	comma := strings.Index(rest, ",")
	if comma < 0 {
		return nil, "", fmt.Errorf("malformed data URL: missing comma")
	}
	header := rest[:comma]
	payload := rest[comma+1:]
	if !strings.Contains(header, ";base64") {
		return nil, "", fmt.Errorf("only base64-encoded data URLs are supported")
	}
	contentType := strings.SplitN(header, ";", 2)[0]
	if _, ok := allowedAvatarTypes[contentType]; !ok {
		return nil, "", fmt.Errorf("unsupported content type %q", contentType)
	}
	bytes, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, "", fmt.Errorf("decode base64: %w", err)
	}
	if len(bytes) == 0 {
		return nil, "", fmt.Errorf("empty avatar")
	}
	if int64(len(bytes)) > maxAvatarBytes {
		return nil, "", fmt.Errorf("avatar exceeds %d bytes", maxAvatarBytes)
	}
	return bytes, contentType, nil
}

const (
	dobLayout    = "2006-01-02"
	profileTTL   = 60 * time.Second
	profileKey   = "user:profile:" // + userID
)

type UserService interface {
	CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*domain.Profile, error)
	GetProfile(ctx context.Context, userID string) (*domain.Profile, error)
	UpdateProfile(ctx context.Context, userID string, req *pb.UpdateProfileRequest) (*domain.Profile, error)
	SetNewsletterSubscription(ctx context.Context, userID string, subscribed bool) (*domain.Profile, error)

	ListPaymentMethods(ctx context.Context, userID string) ([]domain.PaymentMethod, error)
	AddPaymentMethod(ctx context.Context, userID string, req *pb.AddPaymentMethodRequest) (*domain.PaymentMethod, error)
	RemovePaymentMethod(ctx context.Context, userID, id string) error

	ListBankAccounts(ctx context.Context, userID string) ([]domain.BankAccount, error)
	AddBankAccount(ctx context.Context, userID string, req *pb.AddBankAccountRequest) (*domain.BankAccount, error)
	RemoveBankAccount(ctx context.Context, userID, id string) error

	// LookupUsers is a batch identity fetch used by other services (chat-service
	// for the admin conversation list, etc). No cache here — caller is admin-
	// role and traffic is low.
	LookupUsers(ctx context.Context, userIDs []string) ([]domain.Profile, error)
}

type userService struct {
	profiles repository.ProfileRepository
	methods  repository.PaymentMethodRepository
	banks    repository.BankAccountRepository
	cache    *cache.Cache
	logger   *slog.Logger
}

type Deps struct {
	Profiles repository.ProfileRepository
	Methods  repository.PaymentMethodRepository
	Banks    repository.BankAccountRepository
	Cache    *cache.Cache
	Logger   *slog.Logger
}

func NewUserService(d Deps) UserService {
	return &userService{
		profiles: d.Profiles,
		methods:  d.Methods,
		banks:    d.Banks,
		cache:    d.Cache,
		logger:   d.Logger,
	}
}

func parseDOB(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(dobLayout, s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func ToProto(p *domain.Profile) *pb.Profile {
	if p == nil {
		return nil
	}
	dob := ""
	if p.DOB != nil {
		dob = p.DOB.Format(dobLayout)
	}
	return &pb.Profile{
		UserId:                 p.UserID,
		Email:                  p.Email,
		FirstName:              p.FirstName,
		LastName:               p.LastName,
		Dob:                    dob,
		Gender:                 p.Gender,
		Phone:                  p.Phone,
		Address:                p.Address,
		AvatarData:             p.AvatarData,
		AvatarContentType:      p.AvatarContentType,
		SubscribedToNewsletter: p.SubscribedToNewsletter,
	}
}

func BankAccountToProto(b *domain.BankAccount) *pb.BankAccount {
	return &pb.BankAccount{
		Id:           b.ID,
		UserId:       b.UserID,
		BankName:     b.BankName,
		HolderName:   b.HolderName,
		AccountLast4: b.AccountLast4,
		CreatedAt:    b.CreatedAt.Unix(),
	}
}

func PaymentMethodToProto(m *domain.PaymentMethod) *pb.PaymentMethod {
	return &pb.PaymentMethod{
		Id:         m.ID,
		UserId:     m.UserID,
		Brand:      m.Brand,
		Last4:      m.Last4,
		HolderName: m.HolderName,
		ExpMonth:   int32(m.ExpMonth),
		ExpYear:    int32(m.ExpYear),
		PspToken:   m.PSPToken,
		CreatedAt:  m.CreatedAt.Unix(),
	}
}

func (s *userService) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*domain.Profile, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if existing, err := s.profiles.FindByID(req.GetUserId()); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, status.Error(codes.Internal, err.Error())
	}

	dob, err := parseDOB(req.GetDob())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid dob: %v", err)
	}

	p := &domain.Profile{
		UserID:                 req.GetUserId(),
		Email:                  req.GetEmail(),
		FirstName:              req.GetFirstName(),
		LastName:               req.GetLastName(),
		DOB:                    dob,
		Gender:                 req.GetGender(),
		SubscribedToNewsletter: req.GetSubscribedToNewsletter(),
	}
	// Decode the inline avatar (data:<mime>;base64,…) into raw bytes + content
	// type and store on the new row. Bad input fails fast so registration
	// returns a clear error rather than a silent avatar drop.
	if du := req.GetAvatarDataUrl(); du != "" {
		data, ct, derr := decodeAvatarDataURL(du)
		if derr != nil {
			return nil, status.Errorf(codes.InvalidArgument, "avatar: %v", derr)
		}
		p.AvatarData = data
		p.AvatarContentType = ct
	}
	if err := s.profiles.Create(p); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.invalidateProfile(p.UserID)
	return p, nil
}

func (s *userService) GetProfile(ctx context.Context, userID string) (*domain.Profile, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if cached := s.getCachedProfile(userID); cached != nil {
		return cached, nil
	}
	p, err := s.profiles.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "profile not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.setCachedProfile(p)
	return p, nil
}

func (s *userService) UpdateProfile(ctx context.Context, userID string, req *pb.UpdateProfileRequest) (*domain.Profile, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	p, err := s.profiles.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "profile not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	if v := req.GetFirstName(); v != "" {
		p.FirstName = v
	}
	if v := req.GetLastName(); v != "" {
		p.LastName = v
	}
	if v := req.GetPhone(); v != "" {
		p.Phone = v
	}
	if v := req.GetAddress(); v != "" {
		p.Address = v
	}
	if du := req.GetAvatarDataUrl(); du != "" {
		data, ct, derr := decodeAvatarDataURL(du)
		if derr != nil {
			return nil, status.Errorf(codes.InvalidArgument, "avatar: %v", derr)
		}
		p.AvatarData = data
		p.AvatarContentType = ct
	}

	if err := s.profiles.Update(p); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.invalidateProfile(userID)
	return p, nil
}

func (s *userService) SetNewsletterSubscription(ctx context.Context, userID string, subscribed bool) (*domain.Profile, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	p, err := s.profiles.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "profile not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	p.SubscribedToNewsletter = subscribed
	if err := s.profiles.Update(p); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.invalidateProfile(userID)
	return p, nil
}

// ---------------------------------------------------------------------------
// Payment methods
// ---------------------------------------------------------------------------

func (s *userService) ListPaymentMethods(ctx context.Context, userID string) ([]domain.PaymentMethod, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	out, err := s.methods.ListByUser(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return out, nil
}

func (s *userService) AddPaymentMethod(ctx context.Context, userID string, req *pb.AddPaymentMethodRequest) (*domain.PaymentMethod, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	pan := stripSpaces(req.GetCardNumber())
	if len(pan) < 13 || len(pan) > 19 {
		return nil, status.Error(codes.InvalidArgument, "invalid card number length")
	}
	for _, r := range pan {
		if r < '0' || r > '9' {
			return nil, status.Error(codes.InvalidArgument, "card number must be numeric")
		}
	}
	if req.GetExpMonth() < 1 || req.GetExpMonth() > 12 {
		return nil, status.Error(codes.InvalidArgument, "invalid exp_month")
	}
	if req.GetExpYear() < int32(time.Now().Year()) {
		return nil, status.Error(codes.InvalidArgument, "card is expired")
	}

	brand := detectBrand(pan)
	last4 := pan[len(pan)-4:]
	token := tokenize(pan, req.GetCvv()) // mock PSP — production would call Stripe/Midtrans here

	m := &domain.PaymentMethod{
		UserID:     userID,
		Brand:      brand,
		Last4:      last4,
		HolderName: req.GetHolderName(),
		ExpMonth:   int(req.GetExpMonth()),
		ExpYear:    int(req.GetExpYear()),
		PSPToken:   token,
	}
	if err := s.methods.Create(ctx, m); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return m, nil
}

func (s *userService) RemovePaymentMethod(ctx context.Context, userID, id string) error {
	if userID == "" || id == "" {
		return status.Error(codes.InvalidArgument, "user_id and id are required")
	}
	if err := s.methods.Delete(ctx, userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return status.Error(codes.NotFound, "payment method not found")
		}
		return status.Error(codes.Internal, err.Error())
	}
	return nil
}

// ---------------------------------------------------------------------------
// Bank accounts
// ---------------------------------------------------------------------------

func (s *userService) ListBankAccounts(ctx context.Context, userID string) ([]domain.BankAccount, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	out, err := s.banks.ListByUser(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return out, nil
}

func (s *userService) AddBankAccount(ctx context.Context, userID string, req *pb.AddBankAccountRequest) (*domain.BankAccount, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if strings.TrimSpace(req.GetBankName()) == "" {
		return nil, status.Error(codes.InvalidArgument, "bank_name is required")
	}
	if strings.TrimSpace(req.GetHolderName()) == "" {
		return nil, status.Error(codes.InvalidArgument, "holder_name is required")
	}
	acct := stripSpaces(req.GetAccountNumber())
	if len(acct) < 6 || len(acct) > 24 {
		return nil, status.Error(codes.InvalidArgument, "account number length out of range")
	}
	for _, r := range acct {
		if r < '0' || r > '9' {
			return nil, status.Error(codes.InvalidArgument, "account number must be numeric")
		}
	}
	// Defensive: never persist the full account number.
	last4 := acct[len(acct)-4:]
	b := &domain.BankAccount{
		UserID:       userID,
		BankName:     strings.TrimSpace(req.GetBankName()),
		HolderName:   strings.TrimSpace(req.GetHolderName()),
		AccountLast4: last4,
	}
	if err := s.banks.Create(ctx, b); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return b, nil
}

func (s *userService) RemoveBankAccount(ctx context.Context, userID, id string) error {
	if userID == "" || id == "" {
		return status.Error(codes.InvalidArgument, "user_id and id are required")
	}
	if err := s.banks.Delete(ctx, userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return status.Error(codes.NotFound, "bank account not found")
		}
		return status.Error(codes.Internal, err.Error())
	}
	return nil
}

// LookupUsers fans out a batch profile lookup. Used by chat-service to enrich
// the admin's conversation list with the user's real name + avatar. Profile
// rows missing for any of the requested IDs are silently dropped.
func (s *userService) LookupUsers(ctx context.Context, userIDs []string) ([]domain.Profile, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	profiles, err := s.profiles.FindByIDs(userIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return profiles, nil
}

// ---------------------------------------------------------------------------
// Profile cache helpers (best-effort; cache failures never block the request)
// ---------------------------------------------------------------------------

func (s *userService) getCachedProfile(userID string) *domain.Profile {
	if s.cache == nil {
		return nil
	}
	raw, ok, err := s.cache.Get(profileKey + userID)
	if err != nil || !ok {
		return nil
	}
	var p domain.Profile
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil
	}
	return &p
}

func (s *userService) setCachedProfile(p *domain.Profile) {
	if s.cache == nil || p == nil {
		return
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return
	}
	if err := s.cache.Set(profileKey+p.UserID, raw, profileTTL); err != nil {
		s.logger.Warn("profile cache set failed", "err", err)
	}
}

func (s *userService) invalidateProfile(userID string) {
	if s.cache == nil {
		return
	}
	if err := s.cache.Delete(profileKey + userID); err != nil {
		s.logger.Warn("profile cache delete failed", "err", err)
	}
}

// ---------------------------------------------------------------------------
// Mock PSP helpers
// ---------------------------------------------------------------------------

func stripSpaces(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", "")
}

// detectBrand uses the same leading-digit ranges every real PSP uses.
func detectBrand(pan string) string {
	if len(pan) == 0 {
		return "UNKNOWN"
	}
	switch {
	case pan[0] == '4':
		return "VISA"
	case pan[0] == '3' && len(pan) >= 2 && (pan[1] == '4' || pan[1] == '7'):
		return "AMEX"
	case pan[0] == '5' && len(pan) >= 2 && pan[1] >= '1' && pan[1] <= '5':
		return "MASTERCARD"
	case len(pan) >= 4 && pan[:4] == "6011":
		return "DISCOVER"
	default:
		return "UNKNOWN"
	}
}

// tokenize stands in for a PSP tokenization call. Production code would replace
// this with a network call to Stripe/Midtrans; the contract is the same — give
// back an opaque identifier that lets us charge later without re-handling the PAN.
func tokenize(pan, cvv string) string {
	sum := sha256.Sum256([]byte("travelohi-mock-psp|" + pan + "|" + cvv))
	return "psp_tok_" + hex.EncodeToString(sum[:8])
}
