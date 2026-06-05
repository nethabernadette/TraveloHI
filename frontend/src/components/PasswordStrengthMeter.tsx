import { getPasswordStrength } from "../utils/validators";

interface Props {
  password: string;
}

export function PasswordStrengthMeter({ password }: Props) {
  if (!password) return null;

  const { level, score, label } = getPasswordStrength(password);

  return (
    <div className="password-strength">
      <div className="password-strength__bars">
        {[0, 1, 2, 3].map((i) => (
          <div
            key={i}
            className={`password-strength__bar ${i < score ? `active ${level}` : ""}`}
          />
        ))}
      </div>
      <span className={`password-strength__label ${level}`}>{label}</span>
    </div>
  );
}
