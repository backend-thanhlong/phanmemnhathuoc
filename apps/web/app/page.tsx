import {
  ArrowRight,
  BadgeCheck,
  BarChart3,
  Boxes,
  CalendarClock,
  CheckCircle2,
  ClipboardList,
  FileText,
  Headphones,
  LockKeyhole,
  PackageSearch,
  Pill,
  ReceiptText,
  ShieldCheck,
  ShoppingCart,
  Truck,
  UserRoundCog,
  Users,
  WalletCards,
} from "lucide-react";
import Link from "next/link";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

const navItems = [
  { label: "Trang chủ", href: "#home" },
  { label: "Tính năng", href: "#features" },
  { label: "Bảng giá", href: "#pricing" },
  { label: "Hỗ trợ", href: "#support" },
  { label: "Liên hệ", href: "#contact" },
];

const problems = [
  {
    title: "Tồn kho sai lệch",
    description: "Không kiểm soát chính xác tồn kho, nhập xuất và số lượng theo lô.",
    icon: Boxes,
  },
  {
    title: "Thuốc sắp hết hạn",
    description: "Khó theo dõi thuốc sắp hết hạn và ưu tiên bán theo hạn dùng.",
    icon: CalendarClock,
  },
  {
    title: "Sổ sách thủ công",
    description: "Mất thời gian ghi chép, tổng hợp doanh thu, lợi nhuận và báo cáo.",
    icon: FileText,
  },
  {
    title: "Quản lý nhân viên",
    description: "Khó quản lý ca bán hàng, phân quyền và trách nhiệm thao tác.",
    icon: UserRoundCog,
  },
];

const features = [
  { title: "Bán hàng", description: "Tạo hóa đơn nhanh, hỗ trợ quét mã vạch và thanh toán tại quầy.", icon: ShoppingCart },
  { title: "Quản lý kho", description: "Theo dõi tồn kho, lô, hạn dùng và cảnh báo thuốc cần xử lý.", icon: PackageSearch },
  { title: "Đơn thuốc", description: "Lưu trữ thông tin đơn thuốc, khách hàng và lịch sử bán thuốc.", icon: ClipboardList },
  { title: "Khách hàng", description: "Quản lý hồ sơ, công nợ và lịch sử mua hàng của khách hàng.", icon: Users },
  { title: "Nhà cung cấp", description: "Theo dõi nhập hàng, công nợ và thông tin nhà cung cấp.", icon: Truck },
  { title: "Sổ quỹ", description: "Ghi nhận thu chi, dòng tiền và đối soát theo ca bán hàng.", icon: WalletCards },
  { title: "Báo cáo", description: "Tổng hợp doanh thu, lợi nhuận, tồn kho và hiệu quả vận hành.", icon: BarChart3 },
  { title: "Phân quyền", description: "Thiết lập vai trò, chi nhánh và quyền truy cập cho từng nhân viên.", icon: ShieldCheck },
];

const pricingPlans = ["Cơ bản", "Tiêu chuẩn", "Chuyên nghiệp"];

const dashboardStats = [
  { label: "Doanh thu hôm nay", value: "18,45 triệu", tone: "text-teal-700" },
  { label: "Số hóa đơn", value: "126", tone: "text-sky-700" },
  { label: "Tồn kho", value: "5.420", tone: "text-emerald-700" },
  { label: "Sắp hết hạn", value: "9 lô", tone: "text-rose-700" },
];

export default function LandingPage() {
  return (
    <main id="home" className="min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-30 border-b bg-white/95 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-7xl items-center gap-4 px-4 lg:px-6">
          <Link href="#home" className="flex min-w-0 items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-md bg-primary text-primary-foreground">
              <Pill className="h-5 w-5" />
            </div>
            <span className="truncate text-sm font-semibold sm:text-base">Nhà thuốc An Tâm</span>
          </Link>

          <nav className="hidden flex-1 items-center justify-center gap-1 lg:flex">
            {navItems.map((item) => (
              <a
                key={item.href}
                href={item.href}
                className="rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              >
                {item.label}
              </a>
            ))}
          </nav>

          <div className="ml-auto flex items-center gap-2">
            <Button variant="ghost" asChild>
              <Link href="/login">Đăng nhập</Link>
            </Button>
            <Button asChild>
              <a href="#contact">Đăng ký dùng thử</a>
            </Button>
          </div>
        </div>
      </header>

      <section className="border-b bg-gradient-to-b from-sky-50 via-white to-background">
        <div className="mx-auto grid max-w-7xl gap-10 px-4 py-14 lg:grid-cols-[1fr_520px] lg:px-6 lg:py-20">
          <div className="flex min-w-0 flex-col justify-center">
            <Badge className="mb-5 w-fit" tone="default">
              Giải pháp SaaS cho nhà thuốc
            </Badge>
            <h1 className="max-w-3xl text-4xl font-semibold leading-tight text-slate-950 sm:text-5xl">
              Phần mềm quản lý nhà thuốc toàn diện
            </h1>
            <p className="mt-5 max-w-2xl text-base leading-7 text-slate-600 sm:text-lg">
              Quản lý bán hàng, kho thuốc, đơn thuốc, công nợ, báo cáo doanh thu và vận hành nhà thuốc trên một
              nền tảng duy nhất.
            </p>
            <p className="mt-4 max-w-2xl text-sm leading-6 text-slate-600 sm:text-base">
              Giải pháp hỗ trợ nhà thuốc quản lý bán hàng, tồn kho, đơn thuốc, công nợ, báo cáo doanh thu và liên
              thông dữ liệu theo quy định. Giao diện đơn giản, dễ sử dụng, phù hợp cho nhà thuốc đơn lẻ và chuỗi nhà
              thuốc.
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Button size="lg" asChild>
                <a href="#contact">
                  Đăng ký dùng thử
                  <ArrowRight className="h-4 w-4" />
                </a>
              </Button>
              <Button size="lg" variant="outline" asChild>
                <a href="#features">Xem tính năng</a>
              </Button>
            </div>
          </div>

          <div className="rounded-lg border bg-white p-4 shadow-clinical">
            <div className="flex items-center justify-between border-b pb-4">
              <div>
                <div className="text-sm font-semibold">Dashboard vận hành</div>
                <div className="mt-1 text-xs text-muted-foreground">Chi nhánh trung tâm</div>
              </div>
              <Badge tone="success">Đang hoạt động</Badge>
            </div>
            <div className="grid gap-3 py-4 sm:grid-cols-2">
              {dashboardStats.map((item) => (
                <div key={item.label} className="rounded-md border bg-slate-50 p-3">
                  <div className="text-xs font-medium text-muted-foreground">{item.label}</div>
                  <div className={`mt-2 text-2xl font-semibold ${item.tone}`}>{item.value}</div>
                </div>
              ))}
            </div>
            <div className="space-y-3 rounded-md border bg-slate-950 p-4 text-white">
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium">Cảnh báo cần xử lý</span>
                <Badge tone="warning">Hôm nay</Badge>
              </div>
              {[
                ["Paracetamol 500mg", "Tồn dưới mức tối thiểu"],
                ["Vitamin C 1000mg", "Sắp hết hạn trong 45 ngày"],
                ["Amoxicillin 500mg", "Cần kiểm tra lô nhập"],
              ].map(([name, status]) => (
                <div key={name} className="flex items-center justify-between gap-3 rounded-md bg-white/10 p-3">
                  <div className="min-w-0">
                    <div className="truncate text-sm font-medium">{name}</div>
                    <div className="mt-1 text-xs text-white/65">{status}</div>
                  </div>
                  <CheckCircle2 className="h-4 w-4 shrink-0 text-teal-300" />
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      <section className="mx-auto max-w-7xl px-4 py-14 lg:px-6">
        <div className="max-w-2xl">
          <h2 className="text-2xl font-semibold text-slate-950 sm:text-3xl">Nhà thuốc của bạn đang gặp khó khăn?</h2>
          <p className="mt-3 leading-7 text-slate-600">
            Những điểm nghẽn trong vận hành khiến nhà thuốc mất thời gian, khó kiểm soát dữ liệu và khó mở rộng.
          </p>
        </div>
        <div className="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          {problems.map((item) => (
            <Card key={item.title}>
              <CardHeader>
                <item.icon className="h-6 w-6 text-danger" />
                <CardTitle>{item.title}</CardTitle>
              </CardHeader>
              <CardContent className="text-sm leading-6 text-muted-foreground">{item.description}</CardContent>
            </Card>
          ))}
        </div>
      </section>

      <section className="border-y bg-slate-50">
        <div className="mx-auto max-w-7xl px-4 py-14 lg:px-6">
          <div className="grid gap-8 lg:grid-cols-[0.8fr_1.2fr]">
            <div>
              <Badge tone="success">Giải pháp</Badge>
              <h2 className="mt-4 text-2xl font-semibold text-slate-950 sm:text-3xl">
                Chúng tôi mang đến giải pháp quản lý nhà thuốc hiện đại
              </h2>
            </div>
            <p className="leading-7 text-slate-600">
              Phần mềm giúp số hóa toàn bộ hoạt động vận hành nhà thuốc, từ bán hàng, nhập hàng, kiểm kho, quản lý
              đơn thuốc, khách hàng, nhà cung cấp đến báo cáo và quản trị hệ thống.
            </p>
          </div>
        </div>
      </section>

      <section id="features" className="mx-auto max-w-7xl px-4 py-14 lg:px-6">
        <div className="max-w-2xl">
          <h2 className="text-2xl font-semibold text-slate-950 sm:text-3xl">Tính năng cho vận hành nhà thuốc</h2>
          <p className="mt-3 leading-7 text-slate-600">
            Bộ công cụ tập trung cho bán hàng, kho, công nợ, báo cáo và quản trị nhân sự.
          </p>
        </div>
        <div className="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          {features.map((item) => (
            <Card key={item.title}>
              <CardHeader>
                <item.icon className="h-6 w-6 text-primary" />
                <CardTitle>{item.title}</CardTitle>
              </CardHeader>
              <CardContent className="text-sm leading-6 text-muted-foreground">{item.description}</CardContent>
            </Card>
          ))}
        </div>
      </section>

      <section id="pricing" className="border-y bg-sky-50">
        <div className="mx-auto max-w-7xl px-4 py-14 lg:px-6">
          <div className="max-w-2xl">
            <h2 className="text-2xl font-semibold text-slate-950 sm:text-3xl">Bảng giá linh hoạt</h2>
            <p className="mt-3 leading-7 text-slate-600">
              Chọn gói phù hợp với quy mô vận hành hiện tại của nhà thuốc.
            </p>
          </div>
          <div className="mt-8 grid gap-4 md:grid-cols-3">
            {pricingPlans.map((plan) => (
              <Card key={plan} className={plan === "Tiêu chuẩn" ? "border-primary" : undefined}>
                <CardHeader>
                  {plan === "Tiêu chuẩn" ? <Badge tone="success">Phù hợp phổ biến</Badge> : null}
                  <CardTitle className="text-xl">{plan}</CardTitle>
                </CardHeader>
                <CardContent>
                  <Button className="w-full" variant={plan === "Tiêu chuẩn" ? "default" : "outline"} asChild>
                    <a href="#contact">Tư vấn gói này</a>
                  </Button>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>
      </section>

      <section id="support" className="mx-auto max-w-7xl px-4 py-14 lg:px-6">
        <div className="grid gap-4 md:grid-cols-3">
          {[
            { title: "Triển khai nhanh", icon: BadgeCheck },
            { title: "Hỗ trợ vận hành", icon: Headphones },
            { title: "Dữ liệu bảo mật", icon: LockKeyhole },
          ].map((item) => (
            <div key={item.title} className="flex items-center gap-3 rounded-md border bg-white p-4">
              <item.icon className="h-5 w-5 text-sky-700" />
              <span className="text-sm font-semibold">{item.title}</span>
            </div>
          ))}
        </div>
      </section>

      <footer id="contact" className="border-t bg-slate-950 text-white">
        <div className="mx-auto grid max-w-7xl gap-8 px-4 py-10 lg:grid-cols-[1.2fr_0.8fr_0.8fr] lg:px-6">
          <div>
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-md bg-white text-sky-700">
                <ReceiptText className="h-5 w-5" />
              </div>
              <div className="font-semibold">Công ty phần mềm Nhà thuốc An Tâm</div>
            </div>
            <p className="mt-4 max-w-xl text-sm leading-6 text-white/70">
              Nền tảng quản lý bán hàng, kho thuốc, đơn thuốc, công nợ và báo cáo cho nhà thuốc hiện đại.
            </p>
          </div>
          <div>
            <div className="text-sm font-semibold">Liên hệ</div>
            <div className="mt-3 space-y-2 text-sm text-white/70">
              <div>Hotline: 0900 000 000</div>
              <div>Email: support@nhathuocantam.vn</div>
            </div>
          </div>
          <div>
            <div className="text-sm font-semibold">Pháp lý</div>
            <div className="mt-3 space-y-2 text-sm text-white/70">
              <a className="block hover:text-white" href="#contact">
                Chính sách bảo mật
              </a>
              <a className="block hover:text-white" href="#contact">
                Điều khoản sử dụng
              </a>
            </div>
          </div>
        </div>
      </footer>
    </main>
  );
}
