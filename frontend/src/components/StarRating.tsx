interface Props {
  rating: number; // 0-5 (fractional ok)
  max?: number;
  size?: number;
}

export function StarRating({ rating, max = 5, size = 16 }: Props) {
  const stars = [];
  for (let i = 1; i <= max; i++) {
    const fill = rating >= i ? 1 : rating >= i - 0.5 ? 0.5 : 0;
    stars.push(
      <svg key={i} width={size} height={size} viewBox="0 0 24 24" fill="none">
        <defs>
          <linearGradient id={`star-fill-${i}-${rating}`}>
            <stop offset={`${fill * 100}%`} stopColor="#f59e0b" />
            <stop offset={`${fill * 100}%`} stopColor="transparent" />
          </linearGradient>
        </defs>
        <path
          d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"
          fill={fill === 1 ? "#f59e0b" : fill === 0 ? "var(--c-border)" : `url(#star-fill-${i}-${rating})`}
          stroke="#f59e0b"
          strokeWidth="1"
          strokeLinejoin="round"
        />
      </svg>
    );
  }
  return <span style={{ display: "inline-flex", gap: 2 }}>{stars}</span>;
}
