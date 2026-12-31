import { useId } from "react";

export interface FretlessLogoProps {
  className?: string;
  label?: string;
}

export function FretlessLogo({ className, label }: FretlessLogoProps) {
  const id = useId();
  const bgGradientId = `${id}-bg`;
  const plumGlowId = `${id}-plum`;
  const a11yProps = label
    ? { role: "img" as const, "aria-label": label }
    : { "aria-hidden": true as const };

  return (
    <svg
      viewBox="0 0 32 32"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      {...a11yProps}
    >
      <defs>
        <linearGradient
          id={bgGradientId}
          x1="4"
          y1="2"
          x2="28"
          y2="30"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0%" stopColor="#222a32" />
          <stop offset="55%" stopColor="#191e24" />
          <stop offset="100%" stopColor="#14181d" />
        </linearGradient>
        <radialGradient
          id={plumGlowId}
          cx="0.92"
          cy="0.92"
          r="0.55"
          fx="0.92"
          fy="0.92"
        >
          <stop offset="0%" stopColor="#5f0f40" stopOpacity="0.65" />
          <stop offset="100%" stopColor="#5f0f40" stopOpacity="0" />
        </radialGradient>
      </defs>

      <rect
        x="1"
        y="1"
        width="30"
        height="30"
        rx="7"
        fill={`url(#${bgGradientId})`}
        stroke="#303943"
        strokeWidth="1"
      />
      <rect
        x="1.5"
        y="1.5"
        width="29"
        height="29"
        rx="6.5"
        fill={`url(#${plumGlowId})`}
      />

      <line
        x1="13.5"
        y1="9.5"
        x2="13.5"
        y2="23.5"
        stroke="#3d4956"
        strokeWidth="1"
        strokeLinecap="round"
      />
      <line
        x1="18.25"
        y1="9.5"
        x2="18.25"
        y2="23.5"
        stroke="#3d4956"
        strokeWidth="1"
        strokeLinecap="round"
      />
      <line
        x1="23"
        y1="9.5"
        x2="23"
        y2="23.5"
        stroke="#3d4956"
        strokeWidth="1"
        strokeLinecap="round"
      />

      <rect x="8" y="8" width="2.5" height="16" rx="0.8" fill="#f3f4f6" />
      <rect x="8" y="8" width="14" height="2.5" rx="0.8" fill="#f3f4f6" />
      <rect x="8" y="14.75" width="12.5" height="2.5" rx="0.8" fill="#f3f4f6" />

      <circle
        cx="18.25"
        cy="21"
        r="2.1"
        fill="#0f4c5c"
        stroke="#1b7488"
        strokeWidth="0.6"
      />
      <circle
        cx="23"
        cy="9.25"
        r="2.6"
        fill="#fb8b24"
        stroke="#e36414"
        strokeWidth="0.6"
      />
    </svg>
  );
}
