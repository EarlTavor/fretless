import type { ReactNode } from "react";

interface CardProps {
  title?: string;
  className?: string;
  children: ReactNode;
}

export function Card({ title, className = "", children }: CardProps) {
  return (
    <section
      className={`rounded-lg border border-border bg-surface p-5 ${className}`.trim()}
    >
      {title ? (
        <h2 className="mb-3 text-base font-semibold text-text-primary">
          {title}
        </h2>
      ) : null}
      {children}
    </section>
  );
}
