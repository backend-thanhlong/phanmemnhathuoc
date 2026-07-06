"use client";

import type { ReactNode } from "react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { PURCHASE_STATUS_BADGE_TONES, PURCHASE_STATUS_LABELS } from "@/lib/constants/inventory";

export function RequiredMark() {
  return <span className="text-danger">*</span>;
}

export function Field({
  label,
  required,
  children,
  error,
}: {
  label: string;
  required?: boolean;
  children: ReactNode;
  error?: string;
}) {
  return (
    <label className="grid gap-1.5 text-sm">
      <span className="font-medium">
        {label} {required ? <RequiredMark /> : null}
      </span>
      {children}
      {error ? <span className="text-xs text-danger">{error}</span> : null}
    </label>
  );
}

export function Money({ value }: { value?: string | number }) {
  const amount = Number(value ?? 0);
  return <>{Number.isFinite(amount) ? amount.toLocaleString("vi-VN") : value} đ</>;
}

export function Quantity({ value, unit }: { value?: string | number; unit?: string }) {
  const amount = Number(value ?? 0);
  const formatted = Number.isFinite(amount) ? amount.toLocaleString("vi-VN") : value;
  return (
    <>
      {formatted} {unit}
    </>
  );
}

export function PurchaseStatusBadge({ status }: { status: string }) {
  return <Badge tone={PURCHASE_STATUS_BADGE_TONES[status] ?? "muted"}>{PURCHASE_STATUS_LABELS[status] ?? status}</Badge>;
}

export function ErrorState({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  const description = error instanceof Error ? error.message : String(error);
  return (
    <div className="rounded-md border border-danger/20 bg-danger/5 p-4 text-sm">
      <div className="font-medium text-danger">Không tải được dữ liệu</div>
      <div className="mt-1 text-muted-foreground">{description}</div>
      {onRetry ? (
        <Button type="button" variant="outline" className="mt-3" onClick={onRetry}>
          Thử lại
        </Button>
      ) : null}
    </div>
  );
}

export function EmptyState({ title, description }: { title: string; description?: string }) {
  return (
    <div className="rounded-md border border-dashed bg-muted/20 p-8 text-center">
      <div className="text-sm font-medium">{title}</div>
      {description ? <div className="mt-1 text-sm text-muted-foreground">{description}</div> : null}
    </div>
  );
}
