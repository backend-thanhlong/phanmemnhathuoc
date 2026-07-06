"use client";

import { Loader2, TriangleAlert } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

export function ProductStopSellingDialog({
  open,
  productName,
  loading,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  productName?: string;
  loading: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Ngừng kinh doanh sản phẩm</DialogTitle>
          <DialogDescription>
            Sản phẩm {productName ? `"${productName}"` : "này"} sẽ không còn được dùng cho bán hàng hoặc nhập hàng mới.
          </DialogDescription>
        </DialogHeader>
        <div className="flex gap-3 rounded-md border border-warning/30 bg-warning/10 p-3 text-sm text-warning-foreground">
          <TriangleAlert className="mt-0.5 h-4 w-4 shrink-0" />
          Dữ liệu lịch sử vẫn được giữ nguyên. Thao tác này có thể ảnh hưởng màn hình POS.
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={loading}>
            Hủy
          </Button>
          <Button type="button" variant="warning" onClick={onConfirm} disabled={loading}>
            {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
            Ngừng kinh doanh
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
