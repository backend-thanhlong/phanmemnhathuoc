"use client";

import { useAuthStore, type AuthPayload, type AuthUser } from "@/lib/auth/store";

export const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

export type ApiOptions = RequestInit & {
  auth?: boolean;
  json?: boolean;
};

export async function apiFetch<T>(path: string, options: ApiOptions = {}): Promise<T> {
  const response = await apiRawFetch(path, options);
  return parseResponse<T>(response);
}

export async function apiRawFetch(path: string, options: ApiOptions = {}): Promise<Response> {
  const response = await doFetch(path, options);
  if (response.status !== 401 || options.auth === false) {
    return response;
  }

  const refreshed = await refreshToken();
  if (!refreshed) {
    useAuthStore.getState().clearAuth();
    throw new Error("unauthorized");
  }
  return doFetch(path, options);
}

export async function login(identifier: string, password: string) {
  const payload = await apiFetch<AuthPayload>("/auth/login", {
    auth: false,
    method: "POST",
    body: JSON.stringify({ identifier, password }),
  });
  useAuthStore.getState().setAuth(payload);
  return payload;
}

export async function getMe() {
  const payload = await apiFetch<Pick<AuthPayload, "user" | "tenant" | "branches" | "roles" | "permissions">>(
    "/auth/me",
  );
  useAuthStore.getState().setAccountContext(payload);
  return payload;
}

export async function updateProfile(values: { full_name: string; phone: string }) {
  const payload = await apiFetch<{ user: AuthUser }>("/auth/profile", {
    method: "PATCH",
    body: JSON.stringify(values),
  });
  useAuthStore.getState().setUser(payload.user);
  return payload.user;
}

export async function changePassword(values: { current_password: string; new_password: string }) {
  await apiFetch<void>("/auth/change-password", {
    method: "POST",
    body: JSON.stringify(values),
  });
  useAuthStore.getState().clearAuth();
}

export type AppBranch = {
  id: string;
  code: string;
  name: string;
};

export type UserRoleCode = "ADMIN" | "MANAGER" | "SALES" | "WAREHOUSE";

export type ManagedUser = {
  id: string;
  full_name: string;
  email: string;
  phone?: string;
  status: "active" | "inactive";
  roles: string[];
  branches: AppBranch[];
  created_at?: string;
  updated_at?: string;
};

export type CreateManagedUserInput = {
  full_name: string;
  email: string;
  phone: string;
  password: string;
  role_codes: UserRoleCode[];
  branch_ids: string[];
};

export type UpdateManagedUserInput = {
  full_name: string;
  email: string;
  phone: string;
  status: "active" | "inactive";
};

export async function listUsers() {
  const payload = await apiFetch<{ data: ManagedUser[] }>("/users");
  return payload.data;
}

export async function createUser(values: CreateManagedUserInput) {
  const payload = await apiFetch<{ user: ManagedUser }>("/users", {
    method: "POST",
    body: JSON.stringify(values),
  });
  return payload.user;
}

export async function updateUser(id: string, values: UpdateManagedUserInput) {
  const payload = await apiFetch<{ user: ManagedUser }>(`/users/${id}`, {
    method: "PATCH",
    body: JSON.stringify(values),
  });
  return payload.user;
}

export async function assignUserRoles(id: string, roleCode: UserRoleCode) {
  await apiFetch<void>(`/users/${id}/roles`, {
    method: "POST",
    body: JSON.stringify({ role_codes: [roleCode] }),
  });
}

export async function assignUserBranches(id: string, branchIds: string[]) {
  await apiFetch<void>(`/users/${id}/branches`, {
    method: "POST",
    body: JSON.stringify({ branch_ids: branchIds }),
  });
}

export async function resetUserPassword(id: string, password: string) {
  await apiFetch<void>(`/users/${id}/reset-password`, {
    method: "POST",
    body: JSON.stringify({ password }),
  });
}

export type Pharmacy = {
  id: string;
  name: string;
  code: string;
  status: string;
  created_at: string;
  plan_name: string;
  subscription_status: string;
  payment_status: string;
  ends_at: string;
  branch_count: number;
  user_count: number;
};

export type CreatePharmacyInput = {
  tenant_name: string;
  owner_full_name: string;
  owner_email: string;
  owner_phone: string;
  branch_name: string;
  branch_phone: string;
  branch_address: string;
  plan_id: string;
  trial_days: number;
};

export type CreatePharmacyResult = {
  tenant: { id: string; name: string; code: string; status: string };
  branch: { id: string; name: string; code: string; phone?: string; address?: string };
  owner: { id: string; full_name: string; email: string; phone?: string };
  subscription: Subscription;
  temporary_password: string;
};

export type ResetOwnerPasswordResult = {
  owner: { id: string; full_name: string; email: string; phone?: string };
  temporary_password: string;
};

export type SystemDashboard = {
  tenant_count: number;
  active_tenant_count: number;
  blocked_tenant_count: number;
  new_tenant_count: number;
  branch_count: number;
  user_count: number;
  invoice_count: number;
  gross_sales: string;
  expiring_subscription_count: number;
  open_ticket_count: number;
};

export type Plan = {
  id: string;
  code: string;
  name: string;
  monthly_price: string;
  max_branches: number;
  max_users: number;
  status: string;
};

export type Subscription = {
  id: string;
  tenant_id: string;
  tenant_name?: string;
  plan_id?: string;
  plan_name?: string;
  starts_at: string;
  ends_at: string;
  status: string;
  payment_status: string;
};

export type SupportTicket = {
  id: string;
  tenant_id: string;
  title: string;
  description: string;
  priority: string;
  status: string;
  created_at: string;
};

export async function getSystemDashboard() {
  return apiFetch<SystemDashboard>("/system/dashboard");
}

export async function listPharmacies() {
  const payload = await apiFetch<{ data: Pharmacy[] }>("/system/pharmacies");
  return payload.data;
}

export async function createPharmacy(values: CreatePharmacyInput) {
  return apiFetch<CreatePharmacyResult>("/system/pharmacies", {
    method: "POST",
    body: JSON.stringify(values),
  });
}

export async function updatePharmacyStatus(id: string, status: string) {
  return apiFetch<{ tenant: { id: string; name: string; code: string; status: string } }>(
    `/system/pharmacies/${id}/status`,
    {
      method: "PATCH",
      body: JSON.stringify({ status }),
    },
  );
}

export async function resetPharmacyOwnerPassword(id: string) {
  return apiFetch<ResetOwnerPasswordResult>(`/system/pharmacies/${id}/reset-owner-password`, {
    method: "POST",
  });
}

export async function listPlans() {
  const payload = await apiFetch<{ data: Plan[] }>("/system/plans");
  return payload.data;
}

export async function listSubscriptions() {
  const payload = await apiFetch<{ data: Subscription[] }>("/system/subscriptions");
  return payload.data;
}

export async function listSupportTickets() {
  const payload = await apiFetch<{ data: SupportTicket[] }>("/system/support-tickets");
  return payload.data;
}

export async function logout() {
  const refreshTokenValue = useAuthStore.getState().refreshToken;
  try {
    await apiFetch<void>("/auth/logout", {
      method: "POST",
      body: JSON.stringify({ refresh_token: refreshTokenValue }),
    });
  } finally {
    useAuthStore.getState().clearAuth();
  }
}

async function doFetch(path: string, options: ApiOptions) {
  const state = useAuthStore.getState();
  const headers = new Headers(options.headers);
  if (options.json !== false && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (options.auth !== false && state.accessToken) {
    headers.set("Authorization", `Bearer ${state.accessToken}`);
  }
  if (options.auth !== false && state.activeBranchId) {
    headers.set("X-Branch-ID", state.activeBranchId);
  }
  return fetch(`${API_URL}${path}`, {
    ...options,
    headers,
  });
}

async function refreshToken() {
  const state = useAuthStore.getState();
  if (!state.refreshToken) {
    return false;
  }
  const response = await fetch(`${API_URL}/auth/refresh`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ refresh_token: state.refreshToken }),
  });
  if (!response.ok) {
    return false;
  }
  const payload = (await response.json()) as {
    access_token: string;
    refresh_token: string;
    expires_in: number;
  };
  state.setTokens(payload.access_token, payload.refresh_token);
  return true;
}

async function parseResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || response.statusText);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}
