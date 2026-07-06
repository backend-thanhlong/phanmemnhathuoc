"use client";

import { Building2, CheckCircle2, Copy, KeyRound, Loader2, Plus, ShieldCheck } from "lucide-react";
import { FormEvent, useEffect, useState } from "react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  createPharmacy,
  type CreatePharmacyInput,
  type CreatePharmacyResult,
  getMe,
  listPlans,
  listPharmacies,
  resetPharmacyOwnerPassword,
  type Plan,
  type Pharmacy,
  type ResetOwnerPasswordResult,
  updatePharmacyStatus,
} from "@/lib/api/client";
import { useAuthStore } from "@/lib/auth/store";

const emptyForm: CreatePharmacyInput = {
  tenant_name: "",
  owner_full_name: "",
  owner_email: "",
  owner_phone: "",
  branch_name: "",
  branch_phone: "",
  branch_address: "",
  plan_id: "",
  trial_days: 14,
};

export default function SystemPharmaciesPage() {
  const hasHydrated = useAuthStore((state) => state.hasHydrated);
  const accessToken = useAuthStore((state) => state.accessToken);
  const tenant = useAuthStore((state) => state.tenant);
  const roles = useAuthStore((state) => state.roles);
  const isSystemAdmin = tenant?.code === "SYSTEM" && roles.includes("SUPER_ADMIN");

  const [form, setForm] = useState<CreatePharmacyInput>(emptyForm);
  const [items, setItems] = useState<Pharmacy[]>([]);
  const [plans, setPlans] = useState<Plan[]>([]);
  const [created, setCreated] = useState<CreatePharmacyResult | null>(null);
  const [resetResult, setResetResult] = useState<ResetOwnerPasswordResult | null>(null);
  const [status, setStatus] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [resettingTenantId, setResettingTenantId] = useState("");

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
    void Promise.all([listPharmacies(), listPlans()])
      .then(([pharmacyData, planData]) => {
        setItems(pharmacyData);
        setPlans(planData);
        setForm((current) => ({ ...current, plan_id: current.plan_id || planData[0]?.id || "" }));
      })
      .catch(() => setStatus("Không tải được danh sách nhà thuốc."))
      .finally(() => setIsLoading(false));
  }, [isSystemAdmin]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setStatus("");
    setCreated(null);
    setResetResult(null);

    const payload: CreatePharmacyInput = {
      tenant_name: form.tenant_name.trim(),
      owner_full_name: form.owner_full_name.trim(),
      owner_email: form.owner_email.trim(),
      owner_phone: form.owner_phone.trim(),
      branch_name: form.branch_name.trim(),
      branch_phone: form.branch_phone.trim(),
      branch_address: form.branch_address.trim(),
      plan_id: form.plan_id,
      trial_days: Number(form.trial_days) || 14,
    };
    if (!payload.tenant_name || !payload.owner_full_name || !payload.owner_email) {
      setStatus("Nhập tên nhà thuốc, chủ nhà thuốc và email.");
      return;
    }

    setIsSubmitting(true);
    try {
      const result = await createPharmacy(payload);
      setCreated(result);
      setForm({ ...emptyForm, plan_id: plans[0]?.id || "", trial_days: 14 });
      setItems(await listPharmacies());
    } catch (error) {
      setStatus(error instanceof Error && error.message.includes("owner_email_exists")
        ? "Email chủ nhà thuốc đã tồn tại."
        : "Không tạo được nhà thuốc.");
    } finally {
      setIsSubmitting(false);
    }
  }

  function setField<K extends keyof CreatePharmacyInput>(field: K, value: CreatePharmacyInput[K]) {
    setForm((current) => ({ ...current, [field]: value }));
  }

  async function handleStatus(id: string, status: string) {
    setStatus("");
    try {
      await updatePharmacyStatus(id, status);
      setItems(await listPharmacies());
    } catch {
      setStatus("Không cập nhật được trạng thái nhà thuốc.");
    }
  }

  async function handleResetOwnerPassword(item: Pharmacy) {
    setStatus("");
    setResetResult(null);
    const confirmed = window.confirm(`Đặt lại mật khẩu chủ nhà thuốc "${item.name}"? Mật khẩu cũ sẽ không dùng được nữa.`);
    if (!confirmed) {
      return;
    }

    setResettingTenantId(item.id);
    try {
      setResetResult(await resetPharmacyOwnerPassword(item.id));
      setStatus("Đã tạo mật khẩu tạm mới cho chủ nhà thuốc.");
    } catch {
      setStatus("Không đặt lại được mật khẩu chủ nhà thuốc.");
    } finally {
      setResettingTenantId("");
    }
  }

  return (
    <DashboardLayout contentClassName="grid gap-5 lg:grid-cols-[1fr_420px]">
          <div className="space-y-5">
            {!isSystemAdmin ? (
              <Card>
                <CardContent className="flex items-center gap-3 p-5 text-sm text-slate-600">
                  <ShieldCheck className="h-5 w-5 text-rose-700" />
                  Tài khoản này không có quyền Super Admin hệ thống.
                </CardContent>
              </Card>
            ) : null}

            {isSystemAdmin ? (
              <Card>
                <CardHeader className="flex-row items-center justify-between">
                  <CardTitle>Tạo nhà thuốc mới</CardTitle>
                  <Plus className="h-5 w-5 text-teal-700" />
                </CardHeader>
                <CardContent>
                  <form className="grid gap-4 md:grid-cols-2" onSubmit={handleSubmit}>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Tên nhà thuốc</label>
                      <Input value={form.tenant_name} onChange={(event) => setField("tenant_name", event.target.value)} />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Cửa hàng/chi nhánh đầu tiên</label>
                      <Input
                        placeholder="Để trống để dùng tên nhà thuốc"
                        value={form.branch_name}
                        onChange={(event) => setField("branch_name", event.target.value)}
                      />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Tên chủ nhà thuốc</label>
                      <Input
                        value={form.owner_full_name}
                        onChange={(event) => setField("owner_full_name", event.target.value)}
                      />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Email đăng nhập</label>
                      <Input
                        type="email"
                        value={form.owner_email}
                        onChange={(event) => setField("owner_email", event.target.value)}
                      />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Số điện thoại chủ nhà thuốc</label>
                      <Input value={form.owner_phone} onChange={(event) => setField("owner_phone", event.target.value)} />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Số điện thoại cửa hàng</label>
                      <Input value={form.branch_phone} onChange={(event) => setField("branch_phone", event.target.value)} />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Gói dịch vụ</label>
                      <select
                        className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        value={form.plan_id}
                        onChange={(event) => setField("plan_id", event.target.value)}
                      >
                        {plans.map((plan) => (
                          <option key={plan.id} value={plan.id}>
                            {plan.name} - {Number(plan.monthly_price).toLocaleString("vi-VN")} VND/tháng
                          </option>
                        ))}
                      </select>
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Số ngày dùng thử</label>
                      <Input
                        type="number"
                        min={1}
                        value={form.trial_days}
                        onChange={(event) => setField("trial_days", Number(event.target.value))}
                      />
                    </div>
                    <div className="md:col-span-2">
                      <label className="mb-1.5 block text-sm font-medium">Địa chỉ cửa hàng</label>
                      <Input
                        value={form.branch_address}
                        onChange={(event) => setField("branch_address", event.target.value)}
                      />
                    </div>
                    <div className="flex items-center gap-3 md:col-span-2">
                      <Button type="submit" disabled={isSubmitting}>
                        {isSubmitting ? <Loader2 className="h-4 w-4 animate-spin" /> : <Building2 className="h-4 w-4" />}
                        Tạo nhà thuốc
                      </Button>
                      {status ? <span className="text-sm text-slate-600">{status}</span> : null}
                    </div>
                  </form>
                </CardContent>
              </Card>
            ) : null}

            {created ? (
              <Card className="border-emerald-200 bg-emerald-50">
                <CardHeader className="flex-row items-center justify-between">
                  <CardTitle>Tài khoản đã tạo</CardTitle>
                  <CheckCircle2 className="h-5 w-5 text-emerald-700" />
                </CardHeader>
                <CardContent className="space-y-3">
                  <div className="grid gap-3 md:grid-cols-2">
                    <ResultItem label="Nhà thuốc" value={created.tenant.name} />
                    <ResultItem label="Ma tenant" value={created.tenant.code} />
                    <ResultItem label="Email đăng nhập" value={created.owner.email} />
                    <ResultItem label="Mật khẩu tạm" value={created.temporary_password} />
                    <ResultItem label="Thuê bao" value={`${created.subscription.status} đến ${created.subscription.ends_at}`} />
                  </div>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => void navigator.clipboard?.writeText(`${created.owner.email}\n${created.temporary_password}`)}
                  >
                    <Copy className="h-4 w-4" />
                    Copy tài khoản
                  </Button>
                </CardContent>
              </Card>
            ) : null}

            {resetResult ? (
              <Card className="border-sky-200 bg-sky-50">
                <CardHeader className="flex-row items-center justify-between">
                  <CardTitle>Mật khẩu tạm mới</CardTitle>
                  <KeyRound className="h-5 w-5 text-sky-700" />
                </CardHeader>
                <CardContent className="space-y-3">
                  <div className="grid gap-3 md:grid-cols-2">
                    <ResultItem label="Chủ nhà thuốc" value={resetResult.owner.full_name} />
                    <ResultItem label="Email đăng nhập" value={resetResult.owner.email} />
                    <ResultItem label="Mật khẩu tạm" value={resetResult.temporary_password} />
                  </div>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => void navigator.clipboard?.writeText(`${resetResult.owner.email}\n${resetResult.temporary_password}`)}
                  >
                    <Copy className="h-4 w-4" />
                    Copy tài khoản
                  </Button>
                </CardContent>
              </Card>
            ) : null}
          </div>

          <aside>
            <Card>
              <CardHeader className="flex-row items-center justify-between">
                <CardTitle>Danh sách nhà thuốc</CardTitle>
                {isLoading ? <Loader2 className="h-5 w-5 animate-spin text-slate-500" /> : null}
              </CardHeader>
              <CardContent className="space-y-3">
                {items.map((item) => (
                  <div key={item.id} className="rounded-md border bg-white p-3">
                    <div className="flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <div className="truncate text-sm font-semibold">{item.name}</div>
                        <div className="mt-1 text-xs text-slate-500">
                          {item.code} - {item.plan_name || "Chưa gắn gói"} - {item.branch_count} chi nhánh
                        </div>
                        <div className="mt-1 text-xs text-slate-500">
                          {item.subscription_status || "no_subscription"} / {item.payment_status || "unpaid"} / đến {item.ends_at || "-"}
                        </div>
                      </div>
                      <Badge tone={item.status === "active" ? "success" : "muted"}>{item.status}</Badge>
                    </div>
                    <div className="mt-3 flex gap-2">
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={item.status === "active"}
                        onClick={() => void handleStatus(item.id, "active")}
                      >
                        Mở
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={item.status === "suspended"}
                        onClick={() => void handleStatus(item.id, "suspended")}
                      >
                        Khóa
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={resettingTenantId === item.id}
                        onClick={() => void handleResetOwnerPassword(item)}
                      >
                        {resettingTenantId === item.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <KeyRound className="h-4 w-4" />}
                        Đặt lại mật khẩu
                      </Button>
                    </div>
                  </div>
                ))}
                {isSystemAdmin && !isLoading && items.length === 0 ? (
                  <div className="rounded-md border bg-white p-3 text-sm text-slate-500">Chưa có nhà thuốc nào.</div>
                ) : null}
              </CardContent>
            </Card>
          </aside>
    </DashboardLayout>
  );
}

function ResultItem({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-md border border-emerald-200 bg-white p-3">
      <div className="text-xs font-medium uppercase text-slate-500">{label}</div>
      <div className="mt-2 break-all text-sm font-semibold">{value}</div>
    </div>
  );
}
