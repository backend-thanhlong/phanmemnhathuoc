"use client";

import { Download, Loader2, ShieldAlert } from "lucide-react";
import type React from "react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import {
  PRODUCT_ERROR_MESSAGES,
  PRODUCT_STATUS_BADGE_TONES,
  PRODUCT_STATUS_LABELS,
  PRODUCT_TYPE_LABELS,
  productErrorMessage,
} from "@/lib/constants/products";
import { formatVND } from "@/lib/utils";

export function ProductTypeBadge({ type }: { type?: string }) {
  if (!type) {
    return <span>-</span>;
  }
  return <Badge tone={type === "drug" ? "default" : "muted"}>{PRODUCT_TYPE_LABELS[type as keyof typeof PRODUCT_TYPE_LABELS] ?? type}</Badge>;
}

export function ProductStatusBadge({ status }: { status?: string }) {
  if (!status) {
    return <span>-</span>;
  }
  return (
    <Badge tone={PRODUCT_STATUS_BADGE_TONES[status] ?? "muted"}>
      {PRODUCT_STATUS_LABELS[status as keyof typeof PRODUCT_STATUS_LABELS] ?? status}
    </Badge>
  );
}

export function FieldView({ label, value }: { label: string; value?: React.ReactNode }) {
  return (
    <div className="rounded-md border bg-background p-3">
      <div className="text-xs font-medium uppercase text-muted-foreground">{label}</div>
      <div className="mt-1 min-h-5 break-words text-sm font-medium">{value || "-"}</div>
    </div>
  );
}

export function BooleanBadge({ value }: { value?: boolean }) {
  return <Badge tone={value ? "success" : "muted"}>{value ? "Có" : "Không"}</Badge>;
}

export function MoneyText({ value }: { value?: string | number }) {
  const numberValue = Number(value);
  if (value === undefined || value === "" || Number.isNaN(numberValue)) {
    return <span>-</span>;
  }
  return <span>{formatVND(numberValue)}</span>;
}

export function LoadingRows({ rows = 5, columns = 5 }: { rows?: number; columns?: number }) {
  return (
    <>
      {Array.from({ length: rows }).map((_, rowIndex) => (
        <tr key={rowIndex} className="border-b">
          {Array.from({ length: columns }).map((__, columnIndex) => (
            <td key={columnIndex} className="p-3">
              <Skeleton className="h-5 w-full" />
            </td>
          ))}
        </tr>
      ))}
    </>
  );
}

export function ErrorState({
  error,
  onRetry,
}: {
  error: unknown;
  onRetry?: () => void;
}) {
  return (
    <Alert tone="danger">
      <AlertTitle>Không tải được dữ liệu</AlertTitle>
      <AlertDescription>{productErrorMessage(error)}</AlertDescription>
      {onRetry ? (
        <Button type="button" className="mt-3" variant="outline" size="sm" onClick={onRetry}>
          Thử lại
        </Button>
      ) : null}
    </Alert>
  );
}

export function EmptyState({ title, description }: { title: string; description?: string }) {
  return (
    <div className="rounded-md border bg-background p-6 text-center">
      <div className="text-sm font-semibold">{title}</div>
      {description ? <div className="mt-1 text-sm text-muted-foreground">{description}</div> : null}
    </div>
  );
}

export function PermissionNotice() {
  return (
    <Alert tone="warning">
      <ShieldAlert className="mb-2 h-5 w-5" />
      <AlertTitle>Không có quyền</AlertTitle>
      <AlertDescription>{PRODUCT_ERROR_MESSAGES.PERMISSION_DENIED}</AlertDescription>
    </Alert>
  );
}

export function DownloadButtonContent({ loading, label }: { loading: boolean; label: string }) {
  return (
    <>
      {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <Download className="h-4 w-4" />}
      {label}
    </>
  );
}

export function saveBlob(blob: Blob, fileName: string) {
  const href = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = href;
  anchor.download = fileName;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  URL.revokeObjectURL(href);
}
