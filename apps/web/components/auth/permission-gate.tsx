"use client";

import { useAuthStore } from "@/lib/auth/store";

export function PermissionGate({
  permission,
  children,
}: {
  permission: string;
  children: React.ReactNode;
}) {
  const permissions = useAuthStore((state) => state.permissions);
  if (!permissions.includes(permission)) {
    return null;
  }
  return <>{children}</>;
}

