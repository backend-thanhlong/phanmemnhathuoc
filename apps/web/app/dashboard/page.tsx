import {
  Activity,
  AlertTriangle,
  Barcode,
  CalendarClock,
  CircleDollarSign,
  ClipboardPlus,
  FileText,
  PackagePlus,
  ShoppingCart,
} from "lucide-react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatVND } from "@/lib/utils";

const metrics = [
  { label: "Doanh thu hôm nay", value: formatVND(18450000), tone: "text-teal-700", icon: CircleDollarSign },
  { label: "Hóa đơn", value: "126", tone: "text-sky-700", icon: ShoppingCart },
  { label: "Sắp hết hàng", value: "18", tone: "text-amber-700", icon: AlertTriangle },
  { label: "Sắp hết hạn", value: "9", tone: "text-rose-700", icon: CalendarClock },
];

const inventoryRows = [
  { name: "Paracetamol 500mg", lot: "PCT2407", expiry: "30/09/2027", qty: "5.400 viên", status: "Ổn định", tone: "success" as const },
  { name: "Amoxicillin 500mg", lot: "AMX2405", expiry: "15/11/2026", qty: "820 viên", status: "Cần dồn", tone: "default" as const },
  { name: "Vitamin C 1000mg", lot: "VTC2403", expiry: "20/08/2026", qty: "160 viên", status: "Gần hết hạn", tone: "warning" as const },
  { name: "Omeprazole 20mg", lot: "OMP2404", expiry: "02/12/2026", qty: "310 viên", status: "Cần dồn", tone: "default" as const },
];

const cartItems = [
  { name: "Paracetamol 500mg", unit: "Vỉ", qty: 2, price: 22000 },
  { name: "Vitamin C 1000mg", unit: "Hộp", qty: 1, price: 84000 },
];

export default function DashboardPage() {
  const cartTotal = cartItems.reduce((sum, item) => sum + item.qty * item.price, 0);

  return (
    <DashboardLayout contentClassName="grid gap-5 lg:grid-cols-[1fr_420px]">
          <div className="min-w-0 space-y-5">
            <section className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
              {metrics.map((metric) => (
                <Card key={metric.label}>
                  <CardContent className="flex items-center justify-between p-4">
                    <div>
                      <div className="text-xs font-medium uppercase text-slate-500">{metric.label}</div>
                      <div className="mt-2 text-2xl font-semibold tracking-normal">{metric.value}</div>
                    </div>
                    <metric.icon className={`h-7 w-7 ${metric.tone}`} />
                  </CardContent>
                </Card>
              ))}
            </section>

            <section className="grid gap-5 xl:grid-cols-[1.2fr_0.8fr]">
              <Card>
                <CardHeader className="flex-row items-center justify-between space-y-0">
                  <div>
                  <CardTitle>Tồn kho theo lô</CardTitle>
                    <p className="mt-1 text-sm text-slate-500">Chi nhánh đang chọn</p>
                  </div>
                  <Button variant="outline" size="sm">
                    <PackagePlus className="h-4 w-4" />
                    Nhập hàng
                  </Button>
                </CardHeader>
                <CardContent>
                  <div className="overflow-x-auto">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>Thuốc</TableHead>
                          <TableHead>Lô</TableHead>
                          <TableHead>Hạn dùng</TableHead>
                          <TableHead>Tồn</TableHead>
                          <TableHead>Trạng thái</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {inventoryRows.map((row) => (
                          <TableRow key={`${row.name}-${row.lot}`}>
                            <TableCell className="font-medium">{row.name}</TableCell>
                            <TableCell>{row.lot}</TableCell>
                            <TableCell>{row.expiry}</TableCell>
                            <TableCell>{row.qty}</TableCell>
                            <TableCell>
                              <Badge tone={row.tone}>{row.status}</Badge>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>Cảnh báo vận hành</CardTitle>
                </CardHeader>
                <CardContent className="space-y-3">
                  <div className="rounded-md border border-amber-200 bg-amber-50 p-3">
                    <div className="flex items-center gap-2 text-sm font-semibold text-amber-800">
                      <AlertTriangle className="h-4 w-4" />
                      18 mặt hàng dưới tồn tối thiểu
                    </div>
                    <p className="mt-1 text-sm text-amber-800/80">Ưu tiên kiểm tra Paracetamol dạng siro và gạc y tế.</p>
                  </div>
                  <div className="rounded-md border border-rose-200 bg-rose-50 p-3">
                    <div className="flex items-center gap-2 text-sm font-semibold text-rose-800">
                      <CalendarClock className="h-4 w-4" />
                      9 lô hết hạn trong 60 ngày
                    </div>
                    <p className="mt-1 text-sm text-rose-800/80">Vitamin C 1000mg cần xử lý trước ngày 20/08/2026.</p>
                  </div>
                  <div className="rounded-md border border-blue-200 bg-blue-50 p-3">
                    <div className="flex items-center gap-2 text-sm font-semibold text-blue-800">
                      <ClipboardPlus className="h-4 w-4" />
                      4 đơn thuốc chờ đối soát
                    </div>
                    <p className="mt-1 text-sm text-blue-800/80">Kiểm tra ảnh đơn trước khi hoàn tất ca bán.</p>
                  </div>
                </CardContent>
              </Card>
            </section>

            <Card>
              <CardHeader className="flex-row items-center justify-between">
                <div>
                  <CardTitle>Luồng xử lý đơn thuốc</CardTitle>
                  <p className="mt-1 text-sm text-slate-500">Kiểm soát thuốc kê đơn và audit log</p>
                </div>
                <Badge tone="success">Đang hoạt động</Badge>
              </CardHeader>
              <CardContent>
                <div className="grid gap-3 md:grid-cols-4">
                  {[
                    ["Tiếp nhận", "Ảnh đơn, khách hàng, bác sĩ"],
                    ["Kiểm tra", "Thuốc kê đơn, hàm lượng, cảnh báo"],
                    ["Bán hàng", "FEFO, đơn vị bán, thanh toán"],
                    ["Lưu vết", "Hóa đơn, ảnh đơn, audit log"],
                  ].map(([title, desc], index) => (
                    <div key={title} className="rounded-md border bg-white p-3">
                      <div className="flex h-7 w-7 items-center justify-center rounded-md bg-teal-50 text-sm font-semibold text-teal-800">
                        {index + 1}
                      </div>
                      <div className="mt-3 text-sm font-semibold">{title}</div>
                      <div className="mt-1 text-xs leading-5 text-slate-500">{desc}</div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>

          <aside className="space-y-5">
            <Card>
              <CardHeader className="flex-row items-center justify-between">
                <div>
                  <CardTitle>Bán hàng nhanh</CardTitle>
                  <p className="mt-1 text-sm text-slate-500">POS tại quầy</p>
                </div>
                <Badge tone="muted">Ca sáng</Badge>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="relative">
                  <Barcode className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
                  <Input className="h-12 pl-9" placeholder="Quét mã vạch hoặc tìm thuốc" />
                </div>

                <div className="space-y-2">
                  {cartItems.map((item) => (
                    <div key={item.name} className="flex items-center justify-between rounded-md border p-3">
                      <div>
                        <div className="text-sm font-semibold">{item.name}</div>
                        <div className="mt-1 text-xs text-slate-500">
                          {item.qty} {item.unit} x {formatVND(item.price)}
                        </div>
                      </div>
                      <div className="text-sm font-semibold">{formatVND(item.qty * item.price)}</div>
                    </div>
                  ))}
                </div>

                <div className="rounded-md bg-slate-100 p-3">
                  <div className="flex items-center justify-between text-sm">
                    <span>Tạm tính</span>
                    <span>{formatVND(cartTotal)}</span>
                  </div>
                  <div className="mt-2 flex items-center justify-between text-lg font-semibold">
                    <span>Thanh toán</span>
                    <span>{formatVND(cartTotal)}</span>
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-2">
                  <Button variant="outline">
                    <Activity className="h-4 w-4" />
                    Giữ đơn
                  </Button>
                  <Button>
                    <ShoppingCart className="h-4 w-4" />
                    Thu tiền
                  </Button>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>Công nợ hôm nay</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-500">Khách hàng</span>
                  <span className="font-semibold">{formatVND(7420000)}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-500">Nhà cung cấp</span>
                  <span className="font-semibold">{formatVND(31500000)}</span>
                </div>
                <Button variant="outline" className="w-full">
                  <FileText className="h-4 w-4" />
                  Xem sổ công nợ
                </Button>
              </CardContent>
            </Card>
          </aside>
    </DashboardLayout>
  );
}
