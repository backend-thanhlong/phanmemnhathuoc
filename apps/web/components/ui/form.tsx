import * as React from "react";

import { cn } from "@/lib/utils";

export function FormSection({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <section className={cn("space-y-4 rounded-md border bg-card p-4", className)} {...props} />;
}

export function FormSectionTitle({ className, ...props }: React.HTMLAttributes<HTMLHeadingElement>) {
  return <h2 className={cn("text-base font-semibold leading-6", className)} {...props} />;
}

export function FormGrid({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("grid gap-4 md:grid-cols-2", className)} {...props} />;
}

export function FormField({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("space-y-1.5", className)} {...props} />;
}

export function FormLabel({ className, ...props }: React.LabelHTMLAttributes<HTMLLabelElement>) {
  return <label className={cn("text-sm font-medium leading-5", className)} {...props} />;
}

export function RequiredMark() {
  return <span className="ml-1 text-danger">*</span>;
}

export function FormMessage({ className, children, ...props }: React.HTMLAttributes<HTMLParagraphElement>) {
  if (!children) {
    return null;
  }
  return (
    <p className={cn("text-xs leading-5 text-danger", className)} {...props}>
      {children}
    </p>
  );
}

export function FormHint({ className, children, ...props }: React.HTMLAttributes<HTMLParagraphElement>) {
  if (!children) {
    return null;
  }
  return (
    <p className={cn("text-xs leading-5 text-muted-foreground", className)} {...props}>
      {children}
    </p>
  );
}
