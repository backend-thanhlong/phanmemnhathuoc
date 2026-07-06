"use client";

import { Building2, CreditCard, FileText, Headphones, Loader2, type LucideIcon, Users } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  getMe,
  getSystemDashboard,
  listSubscriptions,
  listSupportTickets,
  type Subscription,
  type SupportTicket,
  type SystemDashboard,
} from "@/lib/api/client";
import { useAuthStore } from "@/lib/auth/store";
import { formatVND } from "@/lib/utils";

export default function SystemDashboardPage() {
  const hasHydrated = useAuthStore((state) => state.hasHydrated);
  const accessToken = useAuthStore((state) => state.accessToken);
  const tenant = useAuthStore((state) => state.tenant);
  const roles = useAuthStore((state) => state.roles);
  const isSystemAdmin = tenant?.code === "SYSTEM" && roles.includes("SUPER_ADMIN");

  const [dashboard, setDashboard] = useState<SystemDashboard | null>(null);
  const [subscriptions, setSubscriptions] = useState<Subscription[]>([]);
  const [tickets, setTickets] = useState<SupportTicket[]>([]);
  const [status, setStatus] = useState("");
  const [isLoading, setIsLoading] = useState(false);

  useEffect(() => {
    if (!hasHydrated || !accessToken) {
      return;
    }
    void getMe().catch(() => setStatus("Không tải được thông tin tài khoản."));
  }, [accessToken, hasHydrated]);

  useEffect(() => {
    if (!isSystemAdmin) {
      return;
    }
    setIsLoading(true);
    void Promise.all([getSystemDashboard(), listSubscriptions(), listSupportTickets()])
      .then(([dashboardData, subscriptionData, ticketData]) => {
        setDashboard(dashboardData);
        setSubscriptions(subscriptionData.slice(0, 6));
        setTickets(ticketData.slice(0, 6));
      })
      .catch(() => setStatus("Không tải được dashboard Super Admin."))
      .finally(() => setIsLoading(false));
  }, [isSystemAdmin]);

  return (
    <DashboardLayout contentClassName="space-y-5">
          {!isSystemAdmin ? (
            <Card>
              <CardContent className="p-5 text-sm text-slate-600">Tài khoản này không có quyền Super Admin hệ thống.</CardContent>
            </Card>
          ) : null}

          {isSystemAdmin ? (
            <>
              <div className="flex items-center justify-between gap-3">
                <div className="text-sm text-slate-500">{status || "Tổng quan vận hành SaaS"}</div>
                {isLoading ? <Loader2 className="h-5 w-5 animate-spin text-slate-500" /> : null}
              </div>

              <section className="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
                <Metric title="Nhà thuốc" value={dashboard?.tenant_count ?? 0} icon={Building2} />
                <Metric title="Đang hoạt động" value={dashboard?.active_tenant_count ?? 0} icon={Users} />
                <Metric title="Sắp hết hạn" value={dashboard?.expiring_subscription_count ?? 0} icon={CreditCard} />
                <Metric title="Ticket mở" value={dashboard?.open_ticket_count ?? 0} icon={Headphones} />
              </section>

              <section className="grid gap-5 lg:grid-cols-[1fr_420px]">
                <Card>
                  <CardHeader className="flex-row items-center justify-between">
                    <CardTitle>Số liệu tổng hợp</CardTitle>
                    <Button variant="outline" asChild>
                      <Link href="/system/pharmacies">
                        <Building2 className="h-4 w-4" />
                        Nhà thuốc
                      </Link>
                    </Button>
                  </CardHeader>
                  <CardContent className="grid gap-3 md:grid-cols-3">
                    <Info label="Tenant mới tháng này" value={dashboard?.new_tenant_count ?? 0} />
                    <Info label="Tổng chi nhánh" value={dashboard?.branch_count ?? 0} />
                    <Info label="Tổng user nhà thuốc" value={dashboard?.user_count ?? 0} />
                    <Info label="Tổng hóa đơn" value={dashboard?.invoice_count ?? 0} />
                    <Info label="GMV vận hành" value={formatVND(Number(dashboard?.gross_sales ?? 0))} />
                    <Info label="Tenant bị chặn" value={dashboard?.blocked_tenant_count ?? 0} />
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle>Thuê bao gần đến hạn</CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-3">
                    {subscriptions.map((item) => (
                      <div key={item.id} className="rounded-md border bg-white p-3">
                        <div className="flex items-center justify-between gap-3">
                          <div>
                            <div className="text-sm font-semibold">{item.tenant_name}</div>
                            <div className="mt-1 text-xs text-slate-500">{item.plan_name} - đến {item.ends_at}</div>
                          </div>
                          <Badge tone={item.payment_status === "paid" ? "success" : "warning"}>{item.payment_status}</Badge>
                        </div>
                      </div>
                    ))}
                    {subscriptions.length === 0 ? <div className="text-sm text-slate-500">Chưa có thuê bao.</div> : null}
                  </CardContent>
                </Card>
              </section>

              <Card>
                <CardHeader className="flex-row items-center justify-between">
                  <CardTitle>Hỗ trợ khách hàng</CardTitle>
                  <FileText className="h-5 w-5 text-sky-700" />
                </CardHeader>
                <CardContent className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
                  {tickets.map((ticket) => (
                    <div key={ticket.id} className="rounded-md border bg-white p-3">
                      <div className="text-sm font-semibold">{ticket.title}</div>
                      <div className="mt-2 flex items-center gap-2">
                        <Badge tone={ticket.priority === "urgent" ? "danger" : "muted"}>{ticket.priority}</Badge>
                        <Badge tone="default">{ticket.status}</Badge>
                      </div>
                    </div>
                  ))}
                  {tickets.length === 0 ? <div className="text-sm text-slate-500">Chưa có ticket hỗ trợ.</div> : null}
                </CardContent>
              </Card>
            </>
          ) : null}
    </DashboardLayout>
  );
}

function Metric({ title, value, icon: Icon }: { title: string; value: number; icon: LucideIcon }) {
  return (
    <Card>
      <CardContent className="flex items-center justify-between p-4">
        <div>
          <div className="text-xs font-medium uppercase text-slate-500">{title}</div>
          <div className="mt-2 text-2xl font-semibold">{value}</div>
        </div>
        <Icon className="h-7 w-7 text-teal-700" />
      </CardContent>
    </Card>
  );
}

function Info({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="rounded-md border bg-white p-3">
      <div className="text-xs font-medium uppercase text-slate-500">{label}</div>
      <div className="mt-2 text-lg font-semibold">{value}</div>
    </div>
  );
}
