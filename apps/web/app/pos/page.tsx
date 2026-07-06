"use client";

import { AlertTriangle, Barcode, Banknote, CreditCard, Printer, QrCode, Search, Trash2 } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { useToast } from "@/components/ui/toast";
import {
  createSaleOrder,
  listCustomers,
  listPrescriptions,
  searchPOSProducts,
  type Customer,
  type POSProduct,
  type Prescription,
  type SaleOrder,
  type SalePaymentPayload,
} from "@/lib/api/sales";
import {
  cartLineDiscount,
  cartSubtotal,
  cartTotal,
  hasOverStockLine,
  hasPrescriptionItems,
  lineTotal,
  usePOSStore,
} from "@/lib/stores/pos-store";

type PaymentMethod = SalePaymentPayload["method"];

export default function POSPage() {
  const { toast } = useToast();
  const lines = usePOSStore((state) => state.lines);
  const orderDiscountAmount = usePOSStore((state) => state.orderDiscountAmount);
  const note = usePOSStore((state) => state.note);
  const clear = usePOSStore((state) => state.clear);
  const total = cartTotal(lines, orderDiscountAmount);
  const needsPrescription = hasPrescriptionItems(lines);
  const overStock = hasOverStockLine(lines);
  const [method, setMethod] = useState<PaymentMethod>("cash");
  const [customer, setCustomer] = useState<Customer | null>(null);
  const [prescription, setPrescription] = useState<Prescription | null>(null);
  const [quickRx, setQuickRx] = useState({ doctor_name: "", clinic_name: "", prescribed_at: new Date().toISOString().slice(0, 10), note: "" });
  const [lastSale, setLastSale] = useState<SaleOrder | null>(null);

  const mutation = useMutation({
    mutationFn: () =>
      createSaleOrder({
        customer_id: customer?.id,
        prescription_id: prescription?.id,
        prescription:
          needsPrescription && !prescription
            ? {
                customer_id: customer?.id,
                doctor_name: quickRx.doctor_name,
                clinic_name: quickRx.clinic_name,
                prescribed_at: quickRx.prescribed_at,
                note: quickRx.note,
              }
            : undefined,
        order_discount_amount: orderDiscountAmount,
        note,
        items: lines.map((line) => ({
          line_key: line.lineKey,
          product_id: line.productId,
          product_unit_id: line.unitId,
          quantity: line.quantity,
          unit_price: line.unitPrice,
          discount_amount: line.discountAmount,
        })),
        payments: [{ method, amount: String(total), note: method === "vietqr" ? "Xác nhận VietQR thủ công" : undefined }],
      }),
    onSuccess: (sale) => {
      setLastSale(sale);
      clear();
      setPrescription(null);
      toast({ title: "Đã thanh toán hóa đơn", description: sale.order_no, tone: "success" });
      window.setTimeout(() => window.print(), 100);
    },
    onError: (error) => toast({ title: "Không tạo được hóa đơn", description: errorMessage(error), tone: "danger" }),
  });

  const canPay =
    lines.length > 0 &&
    total > 0 &&
    !overStock &&
    (!needsPrescription || Boolean(prescription || quickRx.doctor_name || quickRx.clinic_name)) &&
    (method !== "debt" || Boolean(customer));

  return (
    <DashboardLayout contentClassName="space-y-4">
      <div className="flex flex-col gap-2 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-normal">Bán hàng tại quầy</h1>
          <p className="text-sm text-muted-foreground">Tìm nhanh, quét mã vạch, FEFO và trừ kho trong transaction.</p>
        </div>
        <div className="text-right">
          <div className="text-xs text-muted-foreground">Tổng thanh toán</div>
          <div className="text-2xl font-semibold">{money(total)}</div>
        </div>
      </div>

      <div className="grid gap-4 xl:grid-cols-[360px_minmax(0,1fr)_360px]">
        <ProductSearchPanel />
        <CartPanel />
        <div className="space-y-4">
          {needsPrescription ? (
            <PrescriptionPanel
              selected={prescription}
              onSelect={setPrescription}
              quickRx={quickRx}
              onQuickRxChange={setQuickRx}
            />
          ) : null}
          <PaymentPanel
            method={method}
            onMethodChange={setMethod}
            total={total}
            customer={customer}
            onCustomerChange={setCustomer}
          />
          {overStock ? (
            <div className="rounded-md border border-danger/20 bg-danger/5 p-3 text-sm text-danger">
              Có dòng vượt tồn khả dụng. Giảm số lượng trước khi thanh toán.
            </div>
          ) : null}
          <Button className="w-full" size="lg" disabled={!canPay || mutation.isPending} onClick={() => mutation.mutate()}>
            <Banknote className="h-4 w-4" />
            {mutation.isPending ? "Đang xử lý" : "Thanh toán"}
          </Button>
          {lastSale ? (
            <Button className="w-full" variant="outline" onClick={() => window.print()}>
              <Printer className="h-4 w-4" />
              In lại hóa đơn {lastSale.order_no}
            </Button>
          ) : null}
        </div>
      </div>

      <K80Receipt sale={lastSale} />
    </DashboardLayout>
  );
}

function ProductSearchPanel() {
  const addProduct = usePOSStore((state) => state.addProduct);
  const [keyword, setKeyword] = useState("");
  const [debounced, setDebounced] = useState("");

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebounced(keyword.trim()), 120);
    return () => window.clearTimeout(timeout);
  }, [keyword]);

  const results = useQuery({
    queryKey: ["pos-product-search", debounced],
    queryFn: () => searchPOSProducts({ q: debounced, limit: 16 }),
    enabled: debounced.length >= 2,
  });

  function add(product: POSProduct) {
    addProduct(product);
    if (product.matched_barcode && product.matched_barcode === keyword.trim()) {
      setKeyword("");
    }
  }

  return (
    <Card className="h-fit">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <Search className="h-4 w-4" />
          Tìm sản phẩm
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="relative">
          <Barcode className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            autoFocus
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter" && results.data?.[0]) {
                add(results.data[0]);
              }
            }}
            className="pl-9"
            placeholder="Tên thuốc, hoạt chất, mã vạch, số đăng ký"
          />
        </div>
        <div className="space-y-2">
          {results.data?.map((product) => (
            <button
              key={`${product.product_id}-${product.unit_id}-${product.matched_barcode ?? ""}`}
              type="button"
              className="w-full rounded-md border p-3 text-left transition-colors hover:border-primary hover:bg-accent/40"
              onClick={() => add(product)}
            >
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                  <div className="truncate text-sm font-semibold">{product.product_name}</div>
                  <div className="mt-1 text-xs text-muted-foreground">
                    {product.product_code} · {product.unit_name} · tồn {qty(product.available_quantity_base)}
                  </div>
                  {product.next_lot_number ? (
                    <div className="mt-1 text-xs text-muted-foreground">
                      Lô FEFO {product.next_lot_number} · Hạn dùng {date(product.next_expiry_date)}
                    </div>
                  ) : null}
                </div>
                <div className="shrink-0 text-right">
                  <div className="text-sm font-semibold">{money(product.sale_price)}</div>
                  {product.prescription_required ? <Badge tone="warning">Rx</Badge> : null}
                </div>
              </div>
            </button>
          ))}
          {results.isLoading ? <div className="text-sm text-muted-foreground">Đang tìm...</div> : null}
          {debounced.length >= 2 && !results.isLoading && !results.data?.length ? (
            <div className="rounded-md border border-dashed p-4 text-center text-sm text-muted-foreground">Không có kết quả</div>
          ) : null}
        </div>
      </CardContent>
    </Card>
  );
}

function CartPanel() {
  const lines = usePOSStore((state) => state.lines);
  const orderDiscountAmount = usePOSStore((state) => state.orderDiscountAmount);
  const note = usePOSStore((state) => state.note);
  const updateLine = usePOSStore((state) => state.updateLine);
  const removeLine = usePOSStore((state) => state.removeLine);
  const setOrderDiscountAmount = usePOSStore((state) => state.setOrderDiscountAmount);
  const setNote = usePOSStore((state) => state.setNote);
  const subtotal = cartSubtotal(lines);
  const lineDiscount = cartLineDiscount(lines);
  const total = cartTotal(lines, orderDiscountAmount);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Giỏ hàng</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {lines.length ? (
          <div className="space-y-2">
            {lines.map((line) => {
              const overStock = Number(line.quantity || 0) * Number(line.factorToBase || 0) > Number(line.availableQuantityBase || 0);
              return (
                <div key={line.lineKey} className="rounded-md border p-3">
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <div className="font-medium">{line.productName}</div>
                      <div className="mt-1 text-xs text-muted-foreground">
                        {line.productCode} · {line.unitName} · Lô {line.nextLotNumber || "-"} · Hạn dùng {date(line.nextExpiryDate)}
                      </div>
                    </div>
                    <Button size="icon" variant="ghost" onClick={() => removeLine(line.lineKey)} aria-label="Xóa dòng">
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                  <div className="mt-3 grid gap-2 sm:grid-cols-[110px_1fr_1fr_120px]">
                    <label className="grid gap-1 text-xs font-medium text-muted-foreground">
                      Số lượng
                      <Input value={line.quantity} inputMode="decimal" onChange={(event) => updateLine(line.lineKey, { quantity: event.target.value })} />
                    </label>
                    <label className="grid gap-1 text-xs font-medium text-muted-foreground">
                      Đơn giá
                      <Input value={line.unitPrice} inputMode="decimal" onChange={(event) => updateLine(line.lineKey, { unitPrice: event.target.value })} />
                    </label>
                    <label className="grid gap-1 text-xs font-medium text-muted-foreground">
                      Giảm giá dòng
                      <Input value={line.discountAmount} inputMode="decimal" onChange={(event) => updateLine(line.lineKey, { discountAmount: event.target.value })} />
                    </label>
                    <div className="grid gap-1 text-right text-xs font-medium text-muted-foreground">
                      Thành tiền
                      <div className="flex h-10 items-center justify-end text-sm font-semibold text-foreground">{money(lineTotal(line))}</div>
                    </div>
                  </div>
                  {overStock ? (
                    <div className="mt-2 flex items-center gap-2 text-xs text-danger">
                      <AlertTriangle className="h-3.5 w-3.5" />
                      Vượt tồn khả dụng {qty(line.availableQuantityBase)} đơn vị cơ sở
                    </div>
                  ) : null}
                </div>
              );
            })}
          </div>
        ) : (
          <div className="rounded-md border border-dashed p-8 text-center text-sm text-muted-foreground">Chưa có sản phẩm trong giỏ</div>
        )}
        <div className="grid gap-3 md:grid-cols-2">
          <label className="grid gap-1 text-sm">
            <span>Giảm giá hóa đơn</span>
            <Input value={orderDiscountAmount} inputMode="decimal" onChange={(event) => setOrderDiscountAmount(event.target.value)} />
          </label>
          <label className="grid gap-1 text-sm">
            <span>Ghi chú</span>
            <Input value={note} onChange={(event) => setNote(event.target.value)} />
          </label>
        </div>
        <div className="rounded-md border bg-muted/30 p-3 text-sm">
          <Row label="Tạm tính" value={money(subtotal)} />
          <Row label="Giảm dòng" value={money(lineDiscount)} />
          <Row label="Giảm hóa đơn" value={money(orderDiscountAmount)} />
          <Row label="Thanh toán" value={money(total)} strong />
        </div>
      </CardContent>
    </Card>
  );
}

function PrescriptionPanel({
  selected,
  onSelect,
  quickRx,
  onQuickRxChange,
}: {
  selected: Prescription | null;
  onSelect: (value: Prescription | null) => void;
  quickRx: { doctor_name: string; clinic_name: string; prescribed_at: string; note: string };
  onQuickRxChange: (value: { doctor_name: string; clinic_name: string; prescribed_at: string; note: string }) => void;
}) {
  const [search, setSearch] = useState("");
  const prescriptions = useQuery({
    queryKey: ["pos-prescriptions", search],
    queryFn: () => listPrescriptions({ search, limit: 8 }),
    enabled: search.trim().length >= 2,
  });
  return (
    <Card className="border-warning/30">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base text-warning-foreground">
          <AlertTriangle className="h-4 w-4" />
          Thuốc kê đơn
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <Input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Tìm đơn thuốc đã lưu" />
        {selected ? (
          <div className="rounded-md border p-2 text-sm">
            Đã chọn: {selected.customer_name || selected.doctor_name || selected.id}
            <Button className="ml-2" size="sm" variant="ghost" onClick={() => onSelect(null)}>
              Bỏ chọn
            </Button>
          </div>
        ) : null}
        {prescriptions.data?.map((rx) => (
          <button key={rx.id} type="button" className="block w-full rounded-md border p-2 text-left text-sm hover:bg-accent" onClick={() => onSelect(rx)}>
            {rx.customer_name || "Đơn thuốc"} · {rx.doctor_name || "Chưa có BS"} · {date(rx.prescribed_at)}
          </button>
        ))}
        {!selected ? (
          <div className="grid gap-2">
            <Input value={quickRx.doctor_name} onChange={(event) => onQuickRxChange({ ...quickRx, doctor_name: event.target.value })} placeholder="Bác sĩ" />
            <Input value={quickRx.clinic_name} onChange={(event) => onQuickRxChange({ ...quickRx, clinic_name: event.target.value })} placeholder="Phòng khám" />
            <Input type="date" value={quickRx.prescribed_at} onChange={(event) => onQuickRxChange({ ...quickRx, prescribed_at: event.target.value })} />
            <Textarea value={quickRx.note} onChange={(event) => onQuickRxChange({ ...quickRx, note: event.target.value })} placeholder="Ghi chú đơn thuốc" />
          </div>
        ) : null}
      </CardContent>
    </Card>
  );
}

function PaymentPanel({
  method,
  onMethodChange,
  total,
  customer,
  onCustomerChange,
}: {
  method: PaymentMethod;
  onMethodChange: (value: PaymentMethod) => void;
  total: number;
  customer: Customer | null;
  onCustomerChange: (value: Customer | null) => void;
}) {
  const [customerSearch, setCustomerSearch] = useState("");
  const customers = useQuery({
    queryKey: ["pos-customers", customerSearch],
    queryFn: () => listCustomers({ search: customerSearch, limit: 8 }),
    enabled: method === "debt" && customerSearch.trim().length >= 2,
  });
  const qrUrl = useMemo(() => vietQRUrl(total), [total]);
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <CreditCard className="h-4 w-4" />
          Thanh toán
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <Select value={method} onChange={(event) => onMethodChange(event.target.value as PaymentMethod)}>
          <option value="cash">Tiền mặt</option>
          <option value="bank_transfer">Chuyển khoản</option>
          <option value="vietqr">VietQR</option>
          <option value="debt">Công nợ</option>
        </Select>
        <div className="rounded-md border bg-muted/30 p-3 text-center">
          <div className="text-xs text-muted-foreground">Số tiền</div>
          <div className="text-2xl font-semibold">{money(total)}</div>
        </div>
        {method === "vietqr" ? (
          <div className="rounded-md border p-3 text-center">
            {qrUrl ? <img src={qrUrl} alt="VietQR" className="mx-auto h-48 w-48" /> : <QrCode className="mx-auto h-24 w-24 text-muted-foreground" />}
            <div className="mt-2 text-xs text-muted-foreground">Nhân viên xác nhận đã nhận tiền trước khi bấm thanh toán.</div>
          </div>
        ) : null}
        {method === "debt" ? (
          <div className="space-y-2">
            <Input value={customerSearch} onChange={(event) => setCustomerSearch(event.target.value)} placeholder="Tìm khách hàng để ghi nợ" />
            {customer ? (
              <div className="rounded-md border p-2 text-sm">
                {customer.full_name} · Nợ hiện tại {money(customer.debt)}
                <Button className="ml-2" size="sm" variant="ghost" onClick={() => onCustomerChange(null)}>
                  Bỏ chọn
                </Button>
              </div>
            ) : null}
            {customers.data?.map((item) => (
              <button key={item.id} type="button" className="block w-full rounded-md border p-2 text-left text-sm hover:bg-accent" onClick={() => onCustomerChange(item)}>
                {item.full_name} · {item.phone || "-"} · Nợ {money(item.debt)}
              </button>
            ))}
          </div>
        ) : null}
      </CardContent>
    </Card>
  );
}

function K80Receipt({ sale }: { sale: SaleOrder | null }) {
  if (!sale) {
    return null;
  }
  return (
    <div className="k80-print-root">
      <div className="k80-receipt">
        <div className="center bold">NHÀ THUỐC</div>
        <div className="center">Hóa đơn bán hàng</div>
        <div>Số: {sale.order_no}</div>
        <div>Ngày: {new Date(sale.created_at).toLocaleString("vi-VN")}</div>
        <hr />
        {sale.items.map((item) => (
          <div key={item.id} className="line">
            <div>{item.product_name}</div>
            <div>
              {qty(item.quantity)} {item.unit_name} x {money(item.unit_price)} = {money(item.line_total)}
            </div>
            <div>
              Lô {item.lot_number} · Hạn dùng {date(item.expiry_date)}
            </div>
          </div>
        ))}
        <hr />
        <Row label="Tạm tính" value={money(sale.subtotal)} />
        <Row label="Giảm giá" value={money(Number(sale.line_discount_amount) + Number(sale.order_discount_amount))} />
        <Row label="Tổng cộng" value={money(sale.total_amount)} strong />
        <div className="center">Cảm ơn quý khách</div>
      </div>
      <style jsx global>{`
        .k80-print-root {
          display: none;
        }
        @media print {
          body > * {
            visibility: hidden;
          }
          .k80-print-root,
          .k80-print-root * {
            visibility: visible;
          }
          .k80-print-root {
            display: block;
            position: absolute;
            inset: 0 auto auto 0;
            width: 80mm;
            background: white;
            color: black;
            font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
            font-size: 11px;
            padding: 4mm;
          }
          .k80-receipt .center {
            text-align: center;
          }
          .k80-receipt .bold {
            font-weight: 700;
          }
          .k80-receipt .line {
            margin: 6px 0;
          }
          @page {
            size: 80mm auto;
            margin: 0;
          }
        }
      `}</style>
    </div>
  );
}

function Row({ label, value, strong }: { label: string; value: string; strong?: boolean }) {
  return (
    <div className={strong ? "mt-1 flex justify-between text-base font-semibold" : "flex justify-between"}>
      <span>{label}</span>
      <span>{value}</span>
    </div>
  );
}

function vietQRUrl(total: number) {
  const bank = process.env.NEXT_PUBLIC_VIETQR_BANK_ID;
  const account = process.env.NEXT_PUBLIC_VIETQR_ACCOUNT_NO;
  if (!bank || !account || total <= 0) {
    return "";
  }
  const name = process.env.NEXT_PUBLIC_VIETQR_ACCOUNT_NAME ?? "NHÀ THUỐC";
  const params = new URLSearchParams({ amount: String(Math.round(total)), addInfo: "Thanh toán POS", accountName: name });
  return `https://img.vietqr.io/image/${bank}-${account}-compact2.png?${params.toString()}`;
}

function money(value?: string | number) {
  const amount = Number(value ?? 0);
  return Number.isFinite(amount) ? `${amount.toLocaleString("vi-VN")} đ` : `${value}`;
}

function qty(value?: string | number) {
  const amount = Number(value ?? 0);
  return Number.isFinite(amount) ? amount.toLocaleString("vi-VN") : `${value}`;
}

function date(value?: string) {
  if (!value) {
    return "-";
  }
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? value : parsed.toLocaleDateString("vi-VN");
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : String(error);
}

