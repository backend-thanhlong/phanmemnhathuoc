"use client";

import { ArrowLeft, CreditCard, Plus } from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { EmptyState, ErrorState, Field, Money } from "@/components/inventory/inventory-ui";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableContainer, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Textarea } from "@/components/ui/textarea";
import { useToast } from "@/components/ui/toast";
import { createSupplierPayment, getSupplier, getSupplierDebt, listSupplierPayments, type SupplierPaymentPayload } from "@/lib/api/inventory";
import { useAuthStore, hasPermission } from "@/lib/auth/store";
import {
  INVENTORY_LABELS,
  INVENTORY_PERMISSIONS,
  INVENTORY_QUERY_KEYS,
  PAYMENT_METHOD_LABELS,
  SUPPLIER_STATUS_LABELS,
  inventoryErrorMessage,
} from "@/lib/constants/inventory";
import { supplierPaymentSchema } from "@/lib/schemas/inventory";

type PaymentFormState = z.infer<typeof supplierPaymentSchema>;

export default function SupplierDetailPage() {
  const params = useParams<{ id: string }>();
  const supplierId = params.id;
  const [paymentOpen, setPaymentOpen] = useState(false);
  const canPay = hasPermission(INVENTORY_PERMISSIONS.supplierDebtPay);

  const supplier = useQuery({
    queryKey: INVENTORY_QUERY_KEYS.supplier(supplierId),
    queryFn: () => getSupplier(supplierId),
  });
  const debt = useQuery({
    queryKey: INVENTORY_QUERY_KEYS.supplierDebt(supplierId),
    queryFn: () => getSupplierDebt(supplierId),
  });
  const payments = useQuery({
    queryKey: INVENTORY_QUERY_KEYS.supplierPayments(supplierId),
    queryFn: () => listSupplierPayments(supplierId),
  });

  return (
    <DashboardLayout contentClassName="space-y-5">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
        <div>
          <Button asChild variant="link" className="mb-1">
            <Link href="/suppliers">
              <ArrowLeft className="h-4 w-4" />
              Nhà cung cấp
            </Link>
          </Button>
          <h1 className="text-2xl font-semibold tracking-normal">{supplier.data?.name ?? "Chi tiết nhà cung cấp"}</h1>
          <p className="mt-1 text-sm text-muted-foreground">{supplier.data?.code}</p>
        </div>
        {canPay ? (
          <Button type="button" onClick={() => setPaymentOpen(true)}>
            <CreditCard className="h-4 w-4" />
            {INVENTORY_LABELS.recordPayment}
          </Button>
        ) : null}
      </div>

      {supplier.isError ? (
        <ErrorState error={supplier.error} onRetry={() => void supplier.refetch()} />
      ) : (
        <div className="grid gap-4 lg:grid-cols-3">
          <Card className="lg:col-span-2">
            <CardHeader>
              <CardTitle>Thông tin nhà cung cấp</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4 md:grid-cols-2">
              <Info label="Mã NCC" value={supplier.data?.code} />
              <Info label="Trạng thái" value={SUPPLIER_STATUS_LABELS[supplier.data?.status ?? ""] ?? supplier.data?.status} />
              <Info label="Mã số thuế" value={supplier.data?.tax_code} />
              <Info label="Người liên hệ" value={supplier.data?.contact_name} />
              <Info label="Điện thoại" value={supplier.data?.phone} />
              <Info label="Email" value={supplier.data?.email} />
              <Info label="Địa chỉ" value={supplier.data?.address} className="md:col-span-2" />
              <Info label="Ghi chú" value={supplier.data?.note} className="md:col-span-2" />
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Công nợ</CardTitle>
              <CardDescription>Tính theo phiếu nhập đã xác nhận</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <MoneyRow label="Tổng nhập" value={debt.data?.total_purchased} />
              <MoneyRow label="Đã thanh toán" value={debt.data?.total_paid} />
              <div className="rounded-md border bg-muted/30 p-3">
                <div className="text-sm text-muted-foreground">Còn phải trả</div>
                <div className="mt-1 text-xl font-semibold text-danger">
                  <Money value={debt.data?.debt_amount} />
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <div>
            <CardTitle>Lịch sử thanh toán</CardTitle>
            <CardDescription>Các khoản đã ghi nhận cho nhà cung cấp này</CardDescription>
          </div>
          {canPay ? (
            <Button type="button" variant="outline" onClick={() => setPaymentOpen(true)}>
              <Plus className="h-4 w-4" />
              Thêm thanh toán
            </Button>
          ) : null}
        </CardHeader>
        <CardContent>
          {payments.isError ? (
            <ErrorState error={payments.error} onRetry={() => void payments.refetch()} />
          ) : payments.isLoading ? (
            <EmptyState title={INVENTORY_LABELS.loading} />
          ) : payments.data?.length ? (
            <TableContainer>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Số phiếu</TableHead>
                    <TableHead>Ngày thanh toán</TableHead>
                    <TableHead>Phương thức</TableHead>
                    <TableHead>Phiếu nhập</TableHead>
                    <TableHead className="text-right">Số tiền</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {payments.data.map((payment) => (
                    <TableRow key={payment.id}>
                      <TableCell className="font-medium">{payment.payment_no}</TableCell>
                      <TableCell>{formatDateTime(payment.paid_at)}</TableCell>
                      <TableCell>
                        <Badge tone="muted">{PAYMENT_METHOD_LABELS[payment.payment_method] ?? payment.payment_method}</Badge>
                      </TableCell>
                      <TableCell>{payment.receipt_no || "-"}</TableCell>
                      <TableCell className="text-right font-medium">
                        <Money value={payment.amount} />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          ) : (
            <EmptyState title="Chưa có lịch sử thanh toán" />
          )}
        </CardContent>
      </Card>

      <PaymentDialog
        open={paymentOpen}
        supplierId={supplierId}
        onOpenChange={setPaymentOpen}
        onSaved={async () => {
          await Promise.all([
            supplier.refetch(),
            debt.refetch(),
            payments.refetch(),
          ]);
          setPaymentOpen(false);
        }}
      />
    </DashboardLayout>
  );
}

function PaymentDialog({
  open,
  supplierId,
  onOpenChange,
  onSaved,
}: {
  open: boolean;
  supplierId: string;
  onOpenChange: (open: boolean) => void;
  onSaved: () => Promise<void>;
}) {
  const { toast } = useToast();
  const activeBranchId = useAuthStore((state) => state.activeBranchId);
  const [values, setValues] = useState<PaymentFormState>({
    branch_id: activeBranchId ?? "",
    purchase_receipt_id: "",
    payment_no: "",
    amount: "",
    payment_method: "cash",
    paid_at: new Date().toISOString().slice(0, 16),
    note: "",
  });
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    if (!open) {
      return;
    }
    setValues({
      branch_id: activeBranchId ?? "",
      purchase_receipt_id: "",
      payment_no: `PTNCC-${Date.now()}`,
      amount: "",
      payment_method: "cash",
      paid_at: new Date().toISOString().slice(0, 16),
      note: "",
    });
    setErrors({});
  }, [activeBranchId, open]);

  const mutation = useMutation({
    mutationFn: (payload: SupplierPaymentPayload) => createSupplierPayment(supplierId, payload),
    onSuccess: async () => {
      toast({ title: "Đã ghi nhận thanh toán", tone: "success" });
      await onSaved();
    },
    onError: (error) => toast({ title: "Không ghi nhận được thanh toán", description: inventoryErrorMessage(error), tone: "danger" }),
  });

  function setField<K extends keyof PaymentFormState>(key: K, value: PaymentFormState[K]) {
    setValues((current) => ({ ...current, [key]: value }));
  }

  function handleSubmit() {
    const parsed = supplierPaymentSchema.safeParse(values);
    if (!parsed.success) {
      setErrors(Object.fromEntries(parsed.error.issues.map((issue) => [issue.path.join("."), issue.message])));
      return;
    }
    mutation.mutate(parsed.data);
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Ghi nhận thanh toán</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4">
          <Field label="Số phiếu thanh toán" required error={errors.payment_no}>
            <Input value={values.payment_no} onChange={(event) => setField("payment_no", event.target.value)} />
          </Field>
          <Field label="Số tiền" required error={errors.amount}>
            <Input value={values.amount} inputMode="decimal" onChange={(event) => setField("amount", event.target.value)} />
          </Field>
          <Field label="Phương thức" error={errors.payment_method}>
            <Select value={values.payment_method} onChange={(event) => setField("payment_method", event.target.value as PaymentFormState["payment_method"])}>
              {Object.entries(PAYMENT_METHOD_LABELS).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Ngày thanh toán" required error={errors.paid_at}>
            <Input type="datetime-local" value={values.paid_at} onChange={(event) => setField("paid_at", event.target.value)} />
          </Field>
          <Field label="Ghi chú" error={errors.note}>
            <Textarea value={values.note ?? ""} onChange={(event) => setField("note", event.target.value)} />
          </Field>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Đóng
          </Button>
          <Button type="button" disabled={mutation.isPending} onClick={handleSubmit}>
            {mutation.isPending ? "Đang lưu" : "Lưu thanh toán"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Info({ label, value, className }: { label: string; value?: string; className?: string }) {
  return (
    <div className={className}>
      <div className="text-xs font-medium uppercase text-muted-foreground">{label}</div>
      <div className="mt-1 text-sm">{value || "-"}</div>
    </div>
  );
}

function MoneyRow({ label, value }: { label: string; value?: string }) {
  return (
    <div className="flex items-center justify-between rounded-md border p-3">
      <span className="text-sm text-muted-foreground">{label}</span>
      <span className="font-medium">
        <Money value={value} />
      </span>
    </div>
  );
}

function formatDateTime(value?: string) {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return date.toLocaleString("vi-VN");
}
