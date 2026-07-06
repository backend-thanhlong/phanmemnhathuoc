"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect } from "react";

import { useAuthStore } from "@/lib/auth/store";

export function RouteGuard({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const hasHydrated = useAuthStore((state) => state.hasHydrated);
  const accessToken = useAuthStore((state) => state.accessToken);

  useEffect(() => {
    if (hasHydrated && !accessToken && pathname !== "/login") {
      router.replace("/login");
    }
  }, [accessToken, hasHydrated, pathname, router]);

  if (!hasHydrated) {
    return <FullPageStatus label="Đang tải..." />;
  }
  if (!accessToken && pathname !== "/login") {
    return <FullPageStatus label="Đang chuyển đến đăng nhập..." />;
  }
  return <>{children}</>;
}

function FullPageStatus({ label }: { label: string }) {
  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4 text-sm text-slate-600">
      {label}
    </main>
  );
}
