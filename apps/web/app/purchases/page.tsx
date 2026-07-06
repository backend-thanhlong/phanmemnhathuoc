"use client";

import { CheckCircle2, Plus, Search, XCircle } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { EmptyState, ErrorState, Field, Money, PurchaseStatusBadge } from "@/components/inventory/inventory-ui";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableContainer, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Textarea } from "@/components/ui/textarea";
import { useToast } from "@/components/ui/toast";
import { listSuppliers, createPurchaseReceipt, confirmPurchaseReceipt, cancelPurchaseReceipt, listPurchaseReceipts, type PurchaseReceiptPayload } from "@/lib/api/inventory";
import { searchProducts, type QuickSearchItem } from "@/lib/api/products";
import { hasPermission, useAuthStore } from "@/lib/auth/store";
import {
  INVENTORY_LABELS,
  INVENTORY_PERMISSIONS,
  INVENTORY_QUERY_KEYS,
  inventoryErrorMessage,
} from "@/lib/constants/inventory";
import { purchaseReceiptSchema } from "@/lib/schemas/inventory";

type PurchaseFormState = z.infer<typeof purchaseReceiptSchema>;
type DraftLine = PurchaseFormState["items"][number] & {
  key: string;
  product_label?: string;
  unit_name?: string;
};

export default function PurchasesPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const activeBranchId = useAuthStore((state) => state.activeBranchId);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [status, setStatus] = useState("");
  const [page, setPage] = useState(1);
  const [createOpen, setCreateOpen] = useState(false);
  const [cancelingId, setCancelingId] = useState<string | null>(null);
  const canCreate = hasPermission(INVENTORY_PERMISSIONS.purchasesCreate);
  const canConfirm = hasPermission(INVENTORY_PERMISSIONS.purchasesConfirm);
  const canCancel = hasPermission(INVENTORY_PERMISSIONS.purchasesCancel);

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(timeout);
  }, [search]);

  const params = useMemo(
    () => ({ search: debouncedSearch, status, page, page_size: 20 }),
    [debouncedSearch, page, status],
  );
  const receipts = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.purchaseReceipts, params],
    queryFn: () => listPurchaseReceipts(params),
  });

  const confirmMutation = useMutation({
    mutationFn: (id: string) => confirmPurchaseReceipt(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.purchaseReceipts });
      await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.inventory });
      toast({ title: "Đã xác nhận nhập kho", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xác nhận được phiếu nhập", description: inventoryErrorMessage(error), tone: "danger" }),
  });

  const cancelMutation = useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) => cancelPurchaseReceipt(id, reason),
    onSuccess: async () => {
      setCancelingId(null);
      await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.purchaseReceipts });
      await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.inventory });
      toast({ title: "Đã hủy phiếu nhập", tone: "success" });
    },
    onError: (error) => toast({ title: "Không hủy được phiếu nhập", description: inventoryErrorMessage(error), tone: "danger" }),
  });

  return (
    <DashboardLayout contentClassName="space-y-5">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-normal">{INVENTORY_LABELS.purchasesTitle}</h1>
          <p className="mt-1 max-w-3xl text-sm text-muted-foreground">{INVENTORY_LABELS.purchasesSubtitle}</p>
        </div>
        {canCreate ? (
          <Button type="button" onClick={() => setCreateOpen(true)}>
            <Plus className="h-4 w-4" />
            {INVENTORY_LABELS.addPurchase}
          </Button>
        ) : null}
      </div>

      <Card>
        <CardContent className="grid gap-3 pt-5 md:grid-cols-[1fr_220px]">
          <div className="relative">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={search}
              onChange={(event) => {
                setPage(1);
                setSearch(event.target.value);
              }}
              placeholder={INVENTORY_LABELS.searchPurchase}
              className="pl-9"
            />
          </div>
          <Select
            value={status}
            onChange={(event) => {
              setPage(1);
              setStatus(event.target.value);
            }}
          >
            <option value="">Tất cả trạng thái</option>
            <option value="draft">Nháp</option>
            <option value="confirmed">Đã nhập kho</option>
            <option value="canceled">Đã hủy</option>
          </Select>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Danh sách phiếu nhập</CardTitle>
          <CardDescription>{receipts.data ? `${receipts.data.total} phiếu nhập` : INVENTORY_LABELS.loading}</CardDescription>
        </CardHeader>
        <CardContent>
          {receipts.isError ? (
            <ErrorState error={receipts.error} onRetry={() => void receipts.refetch()} />
          ) : receipts.isLoading ? (
            <EmptyState title={INVENTORY_LABELS.loading} />
          ) : receipts.data?.data.length ? (
            <TableContainer>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Số phiếu</TableHead>
                    <TableHead>Nhà cung cấp</TableHead>
                    <TableHead>Chi nhánh</TableHead>
                    <TableHead>Ngày nhập</TableHead>
                    <TableHead>Trạng thái</TableHead>
                    <TableHead className="text-right">Tổng tiền</TableHead>
                    <TableHead className="text-right">Thao tác</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {receipts.data.data.map((receipt) => (
                    <TableRow key={receipt.id}>
                      <TableCell className="font-medium">
                        <div>{receipt.receipt_no}</div>
                        <div className="text-xs text-muted-foreground">{receipt.invoice_no || receipt.document_no || ""}</div>
                      </TableCell>
                      <TableCell>{receipt.supplier_name}</TableCell>
                      <TableCell>{receipt.branch_name}</TableCell>
                      <TableCell>{formatDate(receipt.received_at)}</TableCell>
                      <TableCell>
                        <PurchaseStatusBadge status={receipt.status} />
                      </TableCell>
                      <TableCell className="text-right font-medium">
                        <Money value={receipt.total_amount} />
                      </TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          {receipt.status === "draft" && canConfirm ? (
                            <Button type="button" variant="outline" size="sm" disabled={confirmMutation.isPending} onClick={() => confirmMutation.mutate(receipt.id)}>
                              <CheckCircle2 className="h-4 w-4" />
                              Xác nhận
                            </Button>
                          ) : null}
                          {receipt.status === "confirmed" && canCancel ? (
                            <Button type="button" variant="outline" size="sm" onClick={() => setCancelingId(receipt.id)}>
                              <XCircle className="h-4 w-4" />
                              Hủy
                            </Button>
                          ) : null}
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          ) : (
            <EmptyState title={INVENTORY_LABELS.emptyPurchases} />
          )}

          <div className="mt-4 flex items-center justify-between">
            <div className="text-sm text-muted-foreground">
              Trang {receipts.data?.page ?? page} / {receipts.data?.total_pages ?? 1}
            </div>
            <div className="flex gap-2">
              <Button type="button" variant="outline" disabled={page <= 1 || receipts.isLoading} onClick={() => setPage((current) => Math.max(1, current - 1))}>
                Trước
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={receipts.isLoading || page >= (receipts.data?.total_pages ?? 1)}
                onClick={() => setPage((current) => current + 1)}
              >
                Sau
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <PurchaseDialog
        open={createOpen}
        branchId={activeBranchId ?? ""}
        onOpenChange={setCreateOpen}
        onSaved={async () => {
          await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.purchaseReceipts });
          setCreateOpen(false);
        }}
      />
      <CancelDialog
        open={Boolean(cancelingId)}
        loading={cancelMutation.isPending}
        onOpenChange={(open) => !open && setCancelingId(null)}
        onConfirm={(reason) => cancelingId && cancelMutation.mutate({ id: cancelingId, reason })}
      />
    </DashboardLayout>
  );
}

function PurchaseDialog({
  open,
  branchId,
  onOpenChange,
  onSaved,
}: {
  open: boolean;
  branchId: string;
  onOpenChange: (open: boolean) => void;
  onSaved: () => Promise<void>;
}) {
  const { toast } = useToast();
  const branches = useAuthStore((state) => state.branches);
  const [values, setValues] = useState<Omit<PurchaseFormState, "items">>({
    branch_id: branchId,
    supplier_id: "",
    purchase_order_id: "",
    receipt_no: "",
    document_no: "",
    invoice_no: "",
    received_at: new Date().toISOString().slice(0, 16),
    note: "",
  });
  const [items, setItems] = useState<DraftLine[]>([newLine()]);
  const [errors, setErrors] = useState<Record<string, string>>({});

  const suppliers = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.suppliers, "purchase-options"],
    queryFn: () => listSuppliers({ page_size: 100 }),
    enabled: open,
  });

  useEffect(() => {
    if (!open) {
      return;
    }
    setValues({
      branch_id: branchId,
      supplier_id: "",
      purchase_order_id: "",
      receipt_no: `PN-${Date.now()}`,
      document_no: "",
      invoice_no: "",
      received_at: new Date().toISOString().slice(0, 16),
      note: "",
    });
    setItems([newLine()]);
    setErrors({});
  }, [branchId, open]);

  const mutation = useMutation({
    mutationFn: (payload: PurchaseReceiptPayload) => createPurchaseReceipt(payload),
    onSuccess: async () => {
      toast({ title: "Đã tạo phiếu nhập nháp", tone: "success" });
      await onSaved();
    },
    onError: (error) => toast({ title: "Không tạo được phiếu nhập", description: inventoryErrorMessage(error), tone: "danger" }),
  });

  const total = items.reduce((sum, item) => sum + Number(item.quantity || 0) * Number(item.unit_price || 0) - Number(item.discount_amount || 0), 0);

  function submit() {
    const payload = { ...values, received_at: toISO(values.received_at), items };
    const parsed = purchaseReceiptSchema.safeParse(payload);
    if (!parsed.success) {
      setErrors(Object.fromEntries(parsed.error.issues.map((issue) => [issue.path.join("."), issue.message])));
      return;
    }
    mutation.mutate(parsed.data);
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[92vh] max-w-6xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Tạo phiếu nhập hàng</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 lg:grid-cols-4">
          <Field label="Số phiếu nhập" required error={errors.receipt_no}>
            <Input value={values.receipt_no} onChange={(event) => setValues((current) => ({ ...current, receipt_no: event.target.value }))} />
          </Field>
          <Field label="Nhà cung cấp" required error={errors.supplier_id}>
            <Select value={values.supplier_id} onChange={(event) => setValues((current) => ({ ...current, supplier_id: event.target.value }))}>
              <option value="">Chọn nhà cung cấp</option>
              {suppliers.data?.data.map((supplier) => (
                <option key={supplier.id} value={supplier.id}>
                  {supplier.name}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Chi nhánh nhập" required error={errors.branch_id}>
            <Select value={values.branch_id} onChange={(event) => setValues((current) => ({ ...current, branch_id: event.target.value }))}>
              {branches.map((branch) => (
                <option key={branch.id} value={branch.id}>
                  {branch.name}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Ngày nhập" required error={errors.received_at}>
            <Input type="datetime-local" value={values.received_at} onChange={(event) => setValues((current) => ({ ...current, received_at: event.target.value }))} />
          </Field>
          <Field label="Số chứng từ" error={errors.document_no}>
            <Input value={values.document_no ?? ""} onChange={(event) => setValues((current) => ({ ...current, document_no: event.target.value }))} />
          </Field>
          <Field label="Số hóa đơn" error={errors.invoice_no}>
            <Input value={values.invoice_no ?? ""} onChange={(event) => setValues((current) => ({ ...current, invoice_no: event.target.value }))} />
          </Field>
          <div className="lg:col-span-2">
            <Field label="Ghi chú" error={errors.note}>
              <Textarea value={values.note ?? ""} onChange={(event) => setValues((current) => ({ ...current, note: event.target.value }))} />
            </Field>
          </div>
        </div>

        <div className="mt-5 space-y-3">
          <div className="flex items-center justify-between">
            <h3 className="text-base font-semibold">Dòng nhập hàng</h3>
            <Button type="button" variant="outline" onClick={() => setItems((current) => [...current, newLine()])}>
              <Plus className="h-4 w-4" />
              Thêm dòng
            </Button>
          </div>
          {errors.items ? <div className="text-sm text-danger">{errors.items}</div> : null}
          <div className="space-y-3">
            {items.map((item, index) => (
              <PurchaseLineEditor
                key={item.key}
                index={index}
                item={item}
                errors={errors}
                onChange={(next) => setItems((current) => current.map((line) => (line.key === item.key ? next : line)))}
                onRemove={() => setItems((current) => (current.length === 1 ? current : current.filter((line) => line.key !== item.key)))}
              />
            ))}
          </div>
        </div>

        <div className="mt-5 flex justify-end rounded-md border bg-muted/25 p-4">
          <div className="text-right">
            <div className="text-sm text-muted-foreground">Tạm tính</div>
            <div className="text-xl font-semibold">
              <Money value={total} />
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Đóng
          </Button>
          <Button type="button" disabled={mutation.isPending} onClick={submit}>
            {mutation.isPending ? "Đang lưu" : "Lưu phiếu nhập"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function PurchaseLineEditor({
  index,
  item,
  errors,
  onChange,
  onRemove,
}: {
  index: number;
  item: DraftLine;
  errors: Record<string, string>;
  onChange: (item: DraftLine) => void;
  onRemove: () => void;
}) {
  const [keyword, setKeyword] = useState("");
  const results = useQuery({
    queryKey: ["purchase-product-search", index, keyword],
    queryFn: () => searchProducts({ q: keyword, limit: 10 }),
    enabled: keyword.trim().length >= 2,
  });

  function selectProduct(product: QuickSearchItem) {
    onChange({
      ...item,
      product_id: product.product_id,
      product_unit_id: product.unit_id,
      product_label: `${product.product_code} - ${product.product_name}`,
      unit_name: product.unit_name,
    });
    setKeyword("");
  }

  const prefix = `items.${index}`;
  return (
    <div className="rounded-md border p-3">
      <div className="grid gap-3 lg:grid-cols-[minmax(240px,1.6fr)_120px_120px_130px_130px_1fr_auto]">
        <div className="space-y-2">
          <Field label="Sản phẩm / đơn vị nhập" required error={errors[`${prefix}.product_id`] || errors[`${prefix}.product_unit_id`]}>
            <Input value={keyword} onChange={(event) => setKeyword(event.target.value)} placeholder={item.product_label ? `${item.product_label} (${item.unit_name})` : "Gõ mã hoặc tên sản phẩm"} />
          </Field>
          {results.data?.length && keyword ? (
            <div className="max-h-44 overflow-y-auto rounded-md border bg-popover p-1 shadow-clinical">
              {results.data.map((product) => (
                <button
                  key={`${product.product_id}-${product.unit_id}`}
                  type="button"
                  className="block w-full rounded-sm px-2 py-2 text-left text-sm hover:bg-muted"
                  onClick={() => selectProduct(product)}
                >
                  <span className="font-medium">{product.product_code} - {product.product_name}</span>
                  <span className="ml-2 text-xs text-muted-foreground">Đơn vị: {product.unit_name}</span>
                </button>
              ))}
            </div>
          ) : null}
        </div>
        <Field label="Số lượng" required error={errors[`${prefix}.quantity`]}>
          <Input value={item.quantity} inputMode="decimal" onChange={(event) => onChange({ ...item, quantity: event.target.value })} />
        </Field>
        <Field label="Giá nhập" error={errors[`${prefix}.unit_price`]}>
          <Input value={item.unit_price} inputMode="decimal" onChange={(event) => onChange({ ...item, unit_price: event.target.value })} />
        </Field>
        <Field label="Số lô" error={errors[`${prefix}.lot_number`]}>
          <Input value={item.lot_number ?? ""} onChange={(event) => onChange({ ...item, lot_number: event.target.value })} />
        </Field>
        <Field label="Hạn dùng" error={errors[`${prefix}.expiry_date`]}>
          <Input type="date" value={item.expiry_date ?? ""} onChange={(event) => onChange({ ...item, expiry_date: event.target.value })} />
        </Field>
        <Field label="Ghi chú" error={errors[`${prefix}.note`]}>
          <Input value={item.note ?? ""} onChange={(event) => onChange({ ...item, note: event.target.value })} />
        </Field>
        <div className="flex items-end">
          <Button type="button" variant="outline" onClick={onRemove}>
            Xóa
          </Button>
        </div>
      </div>
      <div className="mt-2 text-right text-sm text-muted-foreground">
        Thành tiền: <Money value={Number(item.quantity || 0) * Number(item.unit_price || 0) - Number(item.discount_amount || 0)} />
      </div>
    </div>
  );
}

function CancelDialog({
  open,
  loading,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  loading: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: (reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Hủy phiếu nhập</DialogTitle>
        </DialogHeader>
        <Field label="Lý do hủy">
          <Textarea value={reason} onChange={(event) => setReason(event.target.value)} />
        </Field>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Đóng
          </Button>
          <Button type="button" variant="danger" disabled={loading} onClick={() => onConfirm(reason)}>
            Hủy phiếu nhập
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function newLine(): DraftLine {
  return {
    key: crypto.randomUUID(),
    product_id: "",
    product_unit_id: "",
    quantity: "1",
    unit_price: "0",
    lot_number: "",
    expiry_date: "",
    tax_rate: "0",
    discount_amount: "0",
    note: "",
  };
}

function toISO(value: string) {
  if (!value) {
    return "";
  }
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toISOString();
}

function formatDate(value?: string) {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString("vi-VN");
}
