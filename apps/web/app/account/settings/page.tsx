"use client";

import {
  Building2,
  CheckCircle2,
  KeyRound,
  Loader2,
  MapPin,
  Plus,
  RefreshCw,
  Save,
  ShieldCheck,
  Users,
} from "lucide-react";
import { useRouter } from "next/navigation";
import { FormEvent, useEffect, useState } from "react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  assignUserBranches,
  assignUserRoles,
  changePassword,
  createUser,
  getMe,
  listUsers,
  resetUserPassword,
  updateUser,
  type ManagedUser,
  type UserRoleCode,
} from "@/lib/api/client";
import { useAuthStore } from "@/lib/auth/store";

type PasswordForm = {
  current_password: string;
  new_password: string;
  confirm_password: string;
};

type ManagedUserForm = {
  full_name: string;
  email: string;
  phone: string;
  password: string;
  role_code: UserRoleCode;
  branch_ids: string[];
};

type ManagedUserEditForm = {
  full_name: string;
  email: string;
  phone: string;
  status: "active" | "inactive";
  role_code: UserRoleCode;
  branch_ids: string[];
  password: string;
};

type SettingsSection = "pharmacy" | "users" | "password";

const emptyPasswordForm: PasswordForm = {
  current_password: "",
  new_password: "",
  confirm_password: "",
};

const roleOptions: { code: UserRoleCode; label: string; description: string }[] = [
  { code: "ADMIN", label: "Admin", description: "Quản trị người dùng, chi nhánh và dữ liệu nhà thuốc" },
  { code: "MANAGER", label: "Quản lý", description: "Vận hành, báo cáo, tài chính, hàng hóa và bán hàng" },
  { code: "SALES", label: "Bán hàng", description: "Bán hàng, xem tồn kho và lập đơn thuốc" },
  { code: "WAREHOUSE", label: "Kho", description: "Nhập xuất kho, điều chỉnh tồn và xem hàng hóa" },
];

const emptyManagedUserForm: ManagedUserForm = {
  full_name: "",
  email: "",
  phone: "",
  password: "",
  role_code: "SALES",
  branch_ids: [],
};

const settingsItems: { id: SettingsSection; label: string; icon: typeof Building2 }[] = [
  { id: "pharmacy", label: "Hồ sơ nhà thuốc", icon: Building2 },
  { id: "users", label: "Người dùng & Phân quyền", icon: Users },
  { id: "password", label: "Đổi mật khẩu", icon: KeyRound },
];

export default function AccountSettingsPage() {
  const router = useRouter();
  const hasHydrated = useAuthStore((state) => state.hasHydrated);
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const tenant = useAuthStore((state) => state.tenant);
  const branches = useAuthStore((state) => state.branches);
  const activeBranchId = useAuthStore((state) => state.activeBranchId);
  const roles = useAuthStore((state) => state.roles);
  const permissions = useAuthStore((state) => state.permissions);
  const setActiveBranch = useAuthStore((state) => state.setActiveBranch);

  const [activeSection, setActiveSection] = useState<SettingsSection>("pharmacy");
  const [passwordForm, setPasswordForm] = useState<PasswordForm>(emptyPasswordForm);
  const [passwordStatus, setPasswordStatus] = useState("");
  const [pageError, setPageError] = useState("");
  const [isPasswordSaving, setIsPasswordSaving] = useState(false);
  const [managedUsers, setManagedUsers] = useState<ManagedUser[]>([]);
  const [managedUserForm, setManagedUserForm] = useState<ManagedUserForm>(emptyManagedUserForm);
  const [selectedUserId, setSelectedUserId] = useState("");
  const [editForm, setEditForm] = useState<ManagedUserEditForm | null>(null);
  const [usersStatus, setUsersStatus] = useState("");
  const [isCreateUserOpen, setIsCreateUserOpen] = useState(false);
  const [isEditUserOpen, setIsEditUserOpen] = useState(false);
  const [isUsersLoading, setIsUsersLoading] = useState(false);
  const [isUserSaving, setIsUserSaving] = useState(false);

  const activeBranch = branches.find((branch) => branch.id === activeBranchId);
  const canManageUsers = permissions.includes("user.manage");
  const selectedUser = managedUsers.find((item) => item.id === selectedUserId) ?? null;

  useEffect(() => {
    if (!hasHydrated || !accessToken) {
      return;
    }
    void getMe().catch(() => {
      setPageError("Không tải được thông tin tài khoản.");
    });
  }, [accessToken, hasHydrated]);

  useEffect(() => {
    if (activeSection !== "users" || !accessToken || !canManageUsers) {
      return;
    }
    void loadManagedUsers();
  }, [activeSection, accessToken, canManageUsers]);

  async function loadManagedUsers() {
    setIsUsersLoading(true);
    setUsersStatus("");
    try {
      const data = await listUsers();
      setManagedUsers(data);
      if (data.length > 0) {
        const current = data.find((item) => item.id === selectedUserId) ?? data[0];
        selectManagedUser(current);
      } else {
        setSelectedUserId("");
        setEditForm(null);
      }
    } catch {
      setUsersStatus("Không tải được danh sách người dùng.");
    } finally {
      setIsUsersLoading(false);
    }
  }

  function selectManagedUser(item: ManagedUser) {
    setSelectedUserId(item.id);
    setEditForm({
      full_name: item.full_name,
      email: item.email,
      phone: item.phone ?? "",
      status: item.status,
      role_code: normalizeRole(item.roles),
      branch_ids: item.branches.map((branch) => branch.id),
      password: "",
    });
  }

  function toggleCreateBranch(branchId: string) {
    setManagedUserForm((current) => ({
      ...current,
      branch_ids: toggleValue(current.branch_ids, branchId),
    }));
  }

  function toggleEditBranch(branchId: string) {
    setEditForm((current) =>
      current
        ? {
            ...current,
            branch_ids: toggleValue(current.branch_ids, branchId),
          }
        : current,
    );
  }

  async function handleCreateUser(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setUsersStatus("");
    if (!managedUserForm.full_name.trim() || !managedUserForm.email.trim()) {
      setUsersStatus("Nhập tên và email người dùng.");
      return;
    }
    if (managedUserForm.password.length < 8) {
      setUsersStatus("Mật khẩu phải tối thiểu 8 ký tự.");
      return;
    }
    setIsUserSaving(true);
    try {
      const user = await createUser({
        full_name: managedUserForm.full_name.trim(),
        email: managedUserForm.email.trim(),
        phone: managedUserForm.phone.trim(),
        password: managedUserForm.password,
        role_codes: [managedUserForm.role_code],
        branch_ids: managedUserForm.branch_ids,
      });
      setManagedUserForm(emptyManagedUserForm);
      await loadManagedUsers();
      setIsCreateUserOpen(false);
      setUsersStatus(`Đã tạo tài khoản ${user.email}.`);
    } catch {
      setUsersStatus("Không tạo được người dùng. Kiểm tra email, mật khẩu và quyền thao tác.");
    } finally {
      setIsUserSaving(false);
    }
  }

  async function handleSaveUser() {
    if (!selectedUser || !editForm) {
      return;
    }
    setUsersStatus("");
    if (!editForm.full_name.trim() || !editForm.email.trim()) {
      setUsersStatus("Nhập tên và email người dùng.");
      return;
    }
    setIsUserSaving(true);
    try {
      await updateUser(selectedUser.id, {
        full_name: editForm.full_name.trim(),
        email: editForm.email.trim(),
        phone: editForm.phone.trim(),
        status: editForm.status,
      });
      await assignUserRoles(selectedUser.id, editForm.role_code);
      await assignUserBranches(selectedUser.id, editForm.branch_ids);
      await loadManagedUsers();
      setIsEditUserOpen(false);
      setUsersStatus("Đã cập nhật người dùng.");
    } catch {
      setUsersStatus("Không cập nhật được người dùng. Đảm bảo vẫn còn ít nhất một Admin đang hoạt động.");
    } finally {
      setIsUserSaving(false);
    }
  }

  async function handleResetManagedPassword() {
    if (!selectedUser || !editForm) {
      return;
    }
    setUsersStatus("");
    if (editForm.password.length < 8) {
      setUsersStatus("Mật khẩu mới phải tối thiểu 8 ký tự.");
      return;
    }
    setIsUserSaving(true);
    try {
      await resetUserPassword(selectedUser.id, editForm.password);
      setEditForm((current) => (current ? { ...current, password: "" } : current));
      setUsersStatus("Đã đặt lại mật khẩu người dùng.");
    } catch {
      setUsersStatus("Không đặt lại được mật khẩu.");
    } finally {
      setIsUserSaving(false);
    }
  }

  async function handlePasswordSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPasswordStatus("");

    if (!passwordForm.current_password) {
      setPasswordStatus("Nhập mật khẩu hiện tại.");
      return;
    }
    if (passwordForm.new_password.length < 8) {
      setPasswordStatus("Mật khẩu mới tối thiểu 8 ký tự.");
      return;
    }
    if (passwordForm.new_password !== passwordForm.confirm_password) {
      setPasswordStatus("Xác nhận mật khẩu mới không khớp.");
      return;
    }

    setIsPasswordSaving(true);
    try {
      await changePassword({
        current_password: passwordForm.current_password,
        new_password: passwordForm.new_password,
      });
      setPasswordForm(emptyPasswordForm);
      router.replace("/login");
    } catch {
      setPasswordStatus("Không đổi được mật khẩu.");
    } finally {
      setIsPasswordSaving(false);
    }
  }

  return (
    <DashboardLayout contentClassName="grid gap-5 lg:grid-cols-[260px_1fr]">
          <aside className="lg:sticky lg:top-32 lg:self-start">
            <nav className="flex gap-2 overflow-x-auto rounded-md border bg-white p-2 lg:block lg:space-y-1 lg:overflow-visible">
              {settingsItems.map((item) => {
                const Icon = item.icon;
                const isActive = activeSection === item.id;
                return (
                  <button
                    key={item.id}
                    type="button"
                    className={[
                      "inline-flex h-10 shrink-0 items-center gap-2 rounded-md px-3 text-sm font-medium transition-colors lg:w-full",
                      isActive ? "bg-teal-50 text-teal-800" : "text-slate-600 hover:bg-slate-100",
                    ].join(" ")}
                    onClick={() => setActiveSection(item.id)}
                  >
                    <Icon className="h-4 w-4" />
                    {item.label}
                  </button>
                );
              })}
            </nav>
          </aside>

          <div className="min-w-0 space-y-5">
            {pageError ? (
              <div className="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700">
                {pageError}
              </div>
            ) : null}

            {activeSection === "pharmacy" ? (
              <section className="space-y-5">
                <Card>
                  <CardHeader className="flex-row items-center justify-between">
                    <div>
                      <CardTitle>Hồ sơ nhà thuốc</CardTitle>
                      <p className="mt-1 text-sm text-slate-500">Thông tin đơn vị đang đăng nhập</p>
                    </div>
                    <Building2 className="h-5 w-5 text-teal-700" />
                  </CardHeader>
                  <CardContent className="grid gap-3 md:grid-cols-2">
                    <InfoItem label="Tên nhà thuốc" value={tenant?.name ?? "-"} />
                    <InfoItem label="Ma tenant" value={tenant?.code ?? "-"} />
                    <InfoItem label="Email đăng nhập" value={user?.email ?? "-"} />
                    <InfoItem label="Chi nhánh đang làm việc" value={activeBranch?.name ?? branches[0]?.name ?? "-"} />
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader className="flex-row items-center justify-between">
                    <div>
                      <CardTitle>Chi nhánh</CardTitle>
                      <p className="mt-1 text-sm text-slate-500">Chọn chi nhánh làm việc và xem danh sách chi nhánh được gán</p>
                    </div>
                    <MapPin className="h-5 w-5 text-sky-700" />
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Chi nhánh đang làm việc</label>
                      <select
                        className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        value={activeBranchId ?? ""}
                        onChange={(event) => setActiveBranch(event.target.value)}
                      >
                        {branches.map((branch) => (
                          <option key={branch.id} value={branch.id}>
                            {branch.name}
                          </option>
                        ))}
                      </select>
                    </div>

                    <div className="grid gap-3 md:grid-cols-2">
                      {branches.map((branch) => (
                        <div key={branch.id} className="flex items-center justify-between rounded-md border bg-white p-3">
                          <div className="min-w-0">
                            <div className="truncate text-sm font-semibold">{branch.name}</div>
                            <div className="mt-1 text-xs text-slate-500">{branch.code}</div>
                          </div>
                          {branch.id === activeBranchId ? (
                            <Badge tone="success">
                              <CheckCircle2 className="h-3.5 w-3.5" />
                              Đang chọn
                            </Badge>
                          ) : null}
                        </div>
                      ))}
                      {branches.length === 0 ? (
                        <div className="rounded-md border bg-white p-3 text-sm text-slate-500">Chưa có chi nhánh.</div>
                      ) : null}
                    </div>
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader className="flex-row items-center justify-between">
                    <CardTitle>Quyền tài khoản</CardTitle>
                    <ShieldCheck className="h-5 w-5 text-sky-700" />
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div>
                      <div className="mb-2 text-xs font-medium uppercase text-slate-500">Vai trò</div>
                      <div className="flex flex-wrap gap-2">
                        {roles.map((role) => (
                          <Badge key={role} tone="default">
                            {role}
                          </Badge>
                        ))}
                        {roles.length === 0 ? <span className="text-sm text-slate-500">Chưa có vai trò.</span> : null}
                      </div>
                    </div>
                    <div>
                      <div className="mb-2 text-xs font-medium uppercase text-slate-500">Quyền</div>
                      <div className="flex max-h-40 flex-wrap gap-2 overflow-y-auto pr-1">
                        {permissions.map((permission) => (
                          <Badge key={permission} tone="muted">
                            {permission}
                          </Badge>
                        ))}
                        {permissions.length === 0 ? <span className="text-sm text-slate-500">Chưa có quyền.</span> : null}
                      </div>
                    </div>
                  </CardContent>
                </Card>
              </section>
            ) : null}

            {activeSection === "users" ? (
              <section className="space-y-5">
                {!canManageUsers ? (
                  <div className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800">
                    Tài khoản của bạn chưa có quyền quản lý người dùng.
                  </div>
                ) : null}

                {canManageUsers ? (
                  <>
                    <Card>
                      <CardHeader className="flex-row items-center justify-between">
                        <div>
                          <CardTitle>Người dùng & Phân quyền</CardTitle>
                          <p className="mt-1 text-sm text-slate-500">
                            Tạo tài khoản nhà thuốc và gán vai trò, chi nhánh làm việc
                          </p>
                        </div>
                        <div className="flex items-center gap-2">
                          <Button
                            type="button"
                            onClick={() => {
                              setUsersStatus("");
                              setManagedUserForm(emptyManagedUserForm);
                              setIsCreateUserOpen(true);
                            }}
                          >
                            <Plus className="h-4 w-4" />
                            Tạo mới Người dùng
                          </Button>
                          <Button type="button" variant="outline" onClick={() => void loadManagedUsers()} disabled={isUsersLoading}>
                            {isUsersLoading ? <Loader2 className="h-4 w-4 animate-spin" /> : <RefreshCw className="h-4 w-4" />}
                            Tải lại
                          </Button>
                        </div>
                      </CardHeader>
                      <CardContent>
                        <div className="flex items-center gap-3 text-sm text-slate-600">
                          <Users className="h-4 w-4 text-teal-700" />
                          <span>{usersStatus || "Quản lý danh sách tài khoản, vai trò và chi nhánh truy cập."}</span>
                        </div>
                      </CardContent>
                    </Card>

                    <Dialog open={isCreateUserOpen} onOpenChange={setIsCreateUserOpen}>
                      <DialogContent className="max-w-3xl">
                        <DialogHeader>
                          <DialogTitle>Tạo mới Người dùng</DialogTitle>
                          <DialogDescription>
                            Nhập thông tin tài khoản, vai trò và chi nhánh được truy cập.
                          </DialogDescription>
                        </DialogHeader>
                        <form className="grid gap-4 md:grid-cols-2" onSubmit={handleCreateUser}>
                          <div>
                            <label className="mb-1.5 block text-sm font-medium">Họ tên</label>
                            <Input
                              value={managedUserForm.full_name}
                              onChange={(event) =>
                                setManagedUserForm((current) => ({ ...current, full_name: event.target.value }))
                              }
                            />
                          </div>
                          <div>
                            <label className="mb-1.5 block text-sm font-medium">Email đăng nhập</label>
                            <Input
                              type="email"
                              value={managedUserForm.email}
                              onChange={(event) =>
                                setManagedUserForm((current) => ({ ...current, email: event.target.value }))
                              }
                            />
                          </div>
                          <div>
                            <label className="mb-1.5 block text-sm font-medium">Số điện thoại</label>
                            <Input
                              value={managedUserForm.phone}
                              onChange={(event) =>
                                setManagedUserForm((current) => ({ ...current, phone: event.target.value }))
                              }
                            />
                          </div>
                          <div>
                            <label className="mb-1.5 block text-sm font-medium">Mật khẩu tạm</label>
                            <Input
                              autoComplete="new-password"
                              type="password"
                              value={managedUserForm.password}
                              onChange={(event) =>
                                setManagedUserForm((current) => ({ ...current, password: event.target.value }))
                              }
                            />
                          </div>
                          <div>
                            <label className="mb-1.5 block text-sm font-medium">Vai trò</label>
                            <select
                              className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
                              value={managedUserForm.role_code}
                              onChange={(event) =>
                                setManagedUserForm((current) => ({
                                  ...current,
                                  role_code: event.target.value as UserRoleCode,
                                }))
                              }
                            >
                              {roleOptions.map((role) => (
                                <option key={role.code} value={role.code}>
                                  {role.label}
                                </option>
                              ))}
                            </select>
                          </div>
                          <div className="md:col-span-2">
                            <label className="mb-1.5 block text-sm font-medium">Chi nhánh được truy cập</label>
                            <div className="grid gap-2 md:grid-cols-2 xl:grid-cols-3">
                              {branches.map((branch) => (
                                <label
                                  key={branch.id}
                                  className="flex min-h-10 items-center gap-2 rounded-md border bg-white px-3 py-2 text-sm"
                                >
                                  <input
                                    type="checkbox"
                                    checked={managedUserForm.branch_ids.includes(branch.id)}
                                    onChange={() => toggleCreateBranch(branch.id)}
                                  />
                                  <span className="min-w-0 truncate">{branch.name}</span>
                                </label>
                              ))}
                              {branches.length === 0 ? (
                                <div className="rounded-md border bg-white px-3 py-2 text-sm text-slate-500">
                                  Chưa có chi nhánh để gán.
                                </div>
                              ) : null}
                            </div>
                          </div>
                          {usersStatus ? <div className="text-sm text-slate-600 md:col-span-2">{usersStatus}</div> : null}
                          <DialogFooter className="md:col-span-2">
                            <Button type="button" variant="outline" onClick={() => setIsCreateUserOpen(false)}>
                              Hủy
                            </Button>
                            <Button type="submit" disabled={isUserSaving}>
                              {isUserSaving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4" />}
                              Lưu lại
                            </Button>
                          </DialogFooter>
                        </form>
                      </DialogContent>
                    </Dialog>

                    <div className="space-y-5">
                      <Card>
                        <CardHeader>
                          <CardTitle>Danh sách tài khoản</CardTitle>
                        </CardHeader>
                        <CardContent>
                          {isUsersLoading ? (
                            <div className="mb-3 flex items-center gap-2 rounded-md border bg-white p-3 text-sm text-slate-500">
                              <Loader2 className="h-4 w-4 animate-spin" />
                              Đang tải người dùng
                            </div>
                          ) : null}
                          {managedUsers.length > 0 ? (
                            <TableContainer>
                              <Table>
                                <TableHeader>
                                  <TableRow>
                                    <TableHead>Người dùng</TableHead>
                                    <TableHead>Vai trò</TableHead>
                                    <TableHead>Chi nhánh</TableHead>
                                    <TableHead>Trạng thái</TableHead>
                                    <TableHead className="text-right">Thao tác</TableHead>
                                  </TableRow>
                                </TableHeader>
                                <TableBody>
                                  {managedUsers.map((item) => (
                                    <TableRow key={item.id}>
                                      <TableCell>
                                        <div className="font-medium">{item.full_name}</div>
                                        <div className="mt-1 text-xs text-slate-500">{item.email}</div>
                                        {item.phone ? <div className="mt-1 text-xs text-slate-500">{item.phone}</div> : null}
                                      </TableCell>
                                      <TableCell>
                                        <div className="flex flex-wrap gap-1.5">
                                          {item.roles.map((role) => (
                                            <Badge key={role} tone="default">
                                              {roleLabel(role)}
                                            </Badge>
                                          ))}
                                          {item.roles.length === 0 ? <span className="text-sm text-slate-500">-</span> : null}
                                        </div>
                                      </TableCell>
                                      <TableCell>
                                        <div className="flex flex-wrap gap-1.5">
                                          {item.branches.slice(0, 2).map((branch) => (
                                            <Badge key={branch.id} tone="muted">
                                              {branch.name}
                                            </Badge>
                                          ))}
                                          {item.branches.length > 2 ? <Badge tone="muted">+{item.branches.length - 2}</Badge> : null}
                                          {item.branches.length === 0 ? <span className="text-sm text-slate-500">-</span> : null}
                                        </div>
                                      </TableCell>
                                      <TableCell>
                                        <Badge tone={item.status === "active" ? "success" : "muted"}>
                                          {item.status === "active" ? "Đang hoạt động" : "Tạm khóa"}
                                        </Badge>
                                      </TableCell>
                                      <TableCell className="text-right">
                                        <Button
                                          type="button"
                                          size="sm"
                                          variant="outline"
                                          onClick={() => {
                                            setUsersStatus("");
                                            selectManagedUser(item);
                                            setIsEditUserOpen(true);
                                          }}
                                        >
                                          Sửa
                                        </Button>
                                      </TableCell>
                                    </TableRow>
                                  ))}
                                </TableBody>
                              </Table>
                            </TableContainer>
                          ) : null}
                          {!isUsersLoading && managedUsers.length === 0 ? (
                            <div className="rounded-md border bg-white p-3 text-sm text-slate-500">Chưa có người dùng.</div>
                          ) : null}
                        </CardContent>
                      </Card>

                      <Dialog open={isEditUserOpen} onOpenChange={setIsEditUserOpen}>
                        <DialogContent className="max-w-3xl">
                          <DialogHeader>
                            <DialogTitle>Cập nhật tài khoản</DialogTitle>
                            <DialogDescription>
                              Sửa thông tin, trạng thái, vai trò, chi nhánh và đặt lại mật khẩu người dùng.
                            </DialogDescription>
                          </DialogHeader>
                          {selectedUser && editForm ? (
                            <div className="space-y-5">
                              <div className="grid gap-4 md:grid-cols-2">
                                <div>
                                  <label className="mb-1.5 block text-sm font-medium">Họ tên</label>
                                  <Input
                                    value={editForm.full_name}
                                    onChange={(event) =>
                                      setEditForm((current) =>
                                        current ? { ...current, full_name: event.target.value } : current,
                                      )
                                    }
                                  />
                                </div>
                                <div>
                                  <label className="mb-1.5 block text-sm font-medium">Email đăng nhập</label>
                                  <Input
                                    type="email"
                                    value={editForm.email}
                                    onChange={(event) =>
                                      setEditForm((current) =>
                                        current ? { ...current, email: event.target.value } : current,
                                      )
                                    }
                                  />
                                </div>
                                <div>
                                  <label className="mb-1.5 block text-sm font-medium">Số điện thoại</label>
                                  <Input
                                    value={editForm.phone}
                                    onChange={(event) =>
                                      setEditForm((current) =>
                                        current ? { ...current, phone: event.target.value } : current,
                                      )
                                    }
                                  />
                                </div>
                                <div>
                                  <label className="mb-1.5 block text-sm font-medium">Trạng thái</label>
                                  <select
                                    className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                    value={editForm.status}
                                    onChange={(event) =>
                                      setEditForm((current) =>
                                        current
                                          ? { ...current, status: event.target.value as "active" | "inactive" }
                                          : current,
                                      )
                                    }
                                  >
                                    <option value="active">Đang hoạt động</option>
                                    <option value="inactive">Tạm khóa</option>
                                  </select>
                                </div>
                                <div>
                                  <label className="mb-1.5 block text-sm font-medium">Vai trò</label>
                                  <select
                                    className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                    value={editForm.role_code}
                                    onChange={(event) =>
                                      setEditForm((current) =>
                                        current ? { ...current, role_code: event.target.value as UserRoleCode } : current,
                                      )
                                    }
                                  >
                                    {roleOptions.map((role) => (
                                      <option key={role.code} value={role.code}>
                                        {role.label}
                                      </option>
                                    ))}
                                  </select>
                                </div>
                                <div>
                                  <label className="mb-1.5 block text-sm font-medium">Đặt lại mật khẩu</label>
                                  <div className="flex gap-2">
                                    <Input
                                      autoComplete="new-password"
                                      type="password"
                                      value={editForm.password}
                                      onChange={(event) =>
                                        setEditForm((current) =>
                                          current ? { ...current, password: event.target.value } : current,
                                        )
                                      }
                                    />
                                    <Button
                                      type="button"
                                      variant="outline"
                                      size="icon"
                                      aria-label="Đặt lại mật khẩu"
                                      onClick={() => void handleResetManagedPassword()}
                                      disabled={isUserSaving}
                                    >
                                      <KeyRound className="h-4 w-4" />
                                    </Button>
                                  </div>
                                </div>
                              </div>

                              <div>
                                <label className="mb-1.5 block text-sm font-medium">Chi nhánh được truy cập</label>
                                <div className="grid gap-2 md:grid-cols-2">
                                  {branches.map((branch) => (
                                    <label
                                      key={branch.id}
                                      className="flex min-h-10 items-center gap-2 rounded-md border bg-white px-3 py-2 text-sm"
                                    >
                                      <input
                                        type="checkbox"
                                        checked={editForm.branch_ids.includes(branch.id)}
                                        onChange={() => toggleEditBranch(branch.id)}
                                      />
                                      <span className="min-w-0 truncate">{branch.name}</span>
                                    </label>
                                  ))}
                                </div>
                              </div>

                              <div className="text-xs text-slate-500">
                                Cập nhật role/chi nhánh sẽ áp dụng từ lần đăng nhập hoặc làm mới phiên tiếp theo.
                              </div>

                              <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => setIsEditUserOpen(false)}>
                                  Hủy
                                </Button>
                                <Button type="button" onClick={() => void handleSaveUser()} disabled={isUserSaving}>
                                  {isUserSaving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4" />}
                                  Lưu thay đổi
                                </Button>
                              </DialogFooter>
                            </div>
                          ) : null}
                        </DialogContent>
                      </Dialog>
                    </div>
                  </>
                ) : null}
              </section>
            ) : null}

            {activeSection === "password" ? (
              <Card>
                <CardHeader className="flex-row items-center justify-between">
                  <div>
                    <CardTitle>Đổi mật khẩu</CardTitle>
                    <p className="mt-1 text-sm text-slate-500">Cập nhật mật khẩu cho tài khoản đang đăng nhập</p>
                  </div>
                  <KeyRound className="h-5 w-5 text-sky-700" />
                </CardHeader>
                <CardContent>
                  <form className="grid gap-4 md:grid-cols-3" onSubmit={handlePasswordSubmit}>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Mật khẩu hiện tại</label>
                      <Input
                        autoComplete="current-password"
                        type="password"
                        value={passwordForm.current_password}
                        onChange={(event) =>
                          setPasswordForm((current) => ({ ...current, current_password: event.target.value }))
                        }
                      />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Mật khẩu mới</label>
                      <Input
                        autoComplete="new-password"
                        type="password"
                        value={passwordForm.new_password}
                        onChange={(event) =>
                          setPasswordForm((current) => ({ ...current, new_password: event.target.value }))
                        }
                      />
                    </div>
                    <div>
                      <label className="mb-1.5 block text-sm font-medium">Xác nhận mật khẩu</label>
                      <Input
                        autoComplete="new-password"
                        type="password"
                        value={passwordForm.confirm_password}
                        onChange={(event) =>
                          setPasswordForm((current) => ({ ...current, confirm_password: event.target.value }))
                        }
                      />
                    </div>
                    <div className="flex items-center gap-3 md:col-span-3">
                      <Button type="submit" variant="outline" disabled={isPasswordSaving}>
                        {isPasswordSaving ? <Loader2 className="h-4 w-4 animate-spin" /> : <KeyRound className="h-4 w-4" />}
                        Đổi mật khẩu
                      </Button>
                      {passwordStatus ? <span className="text-sm text-slate-600">{passwordStatus}</span> : null}
                    </div>
                  </form>
                </CardContent>
              </Card>
            ) : null}
          </div>
    </DashboardLayout>
  );
}

function InfoItem({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-md border bg-white p-3">
      <div className="text-xs font-medium uppercase text-slate-500">{label}</div>
      <div className="mt-2 break-words text-sm font-semibold">{value}</div>
    </div>
  );
}

function toggleValue(values: string[], value: string) {
  return values.includes(value) ? values.filter((item) => item !== value) : [...values, value];
}

function normalizeRole(roles: string[]): UserRoleCode {
  const role = roles.find((item): item is UserRoleCode =>
    roleOptions.some((option) => option.code === item),
  );
  return role ?? "SALES";
}

function roleLabel(role: string) {
  return roleOptions.find((option) => option.code === role)?.label ?? role;
}
