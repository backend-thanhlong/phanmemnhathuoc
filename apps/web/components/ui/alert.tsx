import * as React from "react";

import { cn } from "@/lib/utils";

const tones = {
  default: "border-border bg-card text-card-foreground",
  warning: "border-warning/30 bg-warning/10 text-warning-foreground",
  danger: "border-danger/25 bg-danger/10 text-danger",
  success: "border-success/25 bg-success/10 text-success",
};

export function Alert({
  className,
  tone = "default",
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { tone?: keyof typeof tones }) {
  return <div className={cn("rounded-md border p-4 text-sm", tones[tone], className)} role="alert" {...props} />;
}

export function AlertTitle({ className, ...props }: React.HTMLAttributes<HTMLHeadingElement>) {
  return <h3 className={cn("mb-1 font-semibold leading-5", className)} {...props} />;
}

export function AlertDescription({ className, ...props }: React.HTMLAttributes<HTMLParagraphElement>) {
  return <p className={cn("leading-5 opacity-90", className)} {...props} />;
}
