export function BrandLogo({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 28 28"
      width={26}
      height={26}
      aria-hidden
    >
      <circle cx={6} cy={14} r={3.5} fill="currentColor" />
      <circle
        cx={22}
        cy={6}
        r={3}
        fill="none"
        stroke="currentColor"
        strokeWidth={2}
      />
      <circle
        cx={22}
        cy={22}
        r={3}
        fill="none"
        stroke="currentColor"
        strokeWidth={2}
      />
      <path
        d="M9 13l10-6M9 15l10 6"
        stroke="currentColor"
        strokeWidth={2}
        fill="none"
      />
    </svg>
  );
}