"use client";

import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

export type AuthBranch = {
  id: string;
  code: string;
  name: string;
};

export type AuthUser = {
  id: string;
  full_name: string;
  email: string;
  phone?: string;
};

export type AuthTenant = {
  id: string;
  code: string;
  name: string;
};

export type AuthPayload = {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  user: AuthUser;
  tenant: AuthTenant;
  branches: AuthBranch[];
  roles: string[];
  permissions: string[];
};

type AuthState = {
  accessToken: string | null;
  refreshToken: string | null;
  user: AuthUser | null;
  tenant: AuthTenant | null;
  branches: AuthBranch[];
  activeBranchId: string | null;
  roles: string[];
  permissions: string[];
  hasHydrated: boolean;
  setAuth: (payload: AuthPayload) => void;
  setUser: (user: AuthUser) => void;
  setAccountContext: (payload: Pick<AuthPayload, "user" | "tenant" | "branches" | "roles" | "permissions">) => void;
  setTokens: (accessToken: string, refreshToken: string) => void;
  setActiveBranch: (branchId: string) => void;
  clearAuth: () => void;
  setHasHydrated: (value: boolean) => void;
};

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      tenant: null,
      branches: [],
      activeBranchId: null,
      roles: [],
      permissions: [],
      hasHydrated: false,
      setAuth: (payload) =>
        set({
          accessToken: payload.access_token,
          refreshToken: payload.refresh_token,
          user: payload.user,
          tenant: payload.tenant,
          branches: payload.branches ?? [],
          activeBranchId: payload.branches?.[0]?.id ?? null,
          roles: payload.roles ?? [],
          permissions: payload.permissions ?? [],
        }),
      setUser: (user) => set({ user }),
      setAccountContext: (payload) =>
        set((state) => {
          const branches = payload.branches ?? [];
          const hasActiveBranch = branches.some((branch) => branch.id === state.activeBranchId);
          return {
            user: payload.user,
            tenant: payload.tenant,
            branches,
            activeBranchId: hasActiveBranch ? state.activeBranchId : branches[0]?.id ?? null,
            roles: payload.roles ?? [],
            permissions: payload.permissions ?? [],
          };
        }),
      setTokens: (accessToken, refreshToken) => set({ accessToken, refreshToken }),
      setActiveBranch: (branchId) => set({ activeBranchId: branchId }),
      clearAuth: () =>
        set({
          accessToken: null,
          refreshToken: null,
          user: null,
          tenant: null,
          branches: [],
          activeBranchId: null,
          roles: [],
          permissions: [],
        }),
      setHasHydrated: (value) => set({ hasHydrated: value }),
    }),
    {
      name: "nhathuoc-auth",
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({
        accessToken: state.accessToken,
        refreshToken: state.refreshToken,
        user: state.user,
        tenant: state.tenant,
        branches: state.branches,
        activeBranchId: state.activeBranchId,
        roles: state.roles,
        permissions: state.permissions,
      }),
      onRehydrateStorage: () => (state) => {
        if (state) {
          state.setHasHydrated(true);
          return;
        }
        useAuthStore.setState({ hasHydrated: true });
      },
    },
  ),
);

export function hasPermission(permission: string) {
  return useAuthStore.getState().permissions.includes(permission);
}
