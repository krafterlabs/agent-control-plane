export function Logo({ size = 1.25 }: { size?: number }) {
  return (
    <svg className="logo-mark" viewBox="0 0 32 32" role="img" aria-label="ACP" style={{ width: `${size}rem`, height: `${size}rem`, flex: "none", color: "var(--color-accent-base)" }}>
      <g stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" fill="currentColor">
        <path d="M16 16V6M16 16 7 22M16 16l9 6" fill="none" />
        <circle cx="16" cy="16" r="5" stroke="none" />
        <circle cx="16" cy="5.5" r="3" stroke="none" />
        <circle cx="6.5" cy="22" r="3" stroke="none" />
        <circle cx="25.5" cy="22" r="3" stroke="none" />
      </g>
    </svg>
  );
}
