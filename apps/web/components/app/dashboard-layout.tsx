"use client";

import { AppHeader } from "@/components/app/app-header";
import { RouteGuard } from "@/components/auth/route-guard";
import { cn } from "@/lib/utils";

export function DashboardLayout({
  children,
  contentClassName,
}: {
  children: React.ReactNode;
  contentClassName?: string;
}) {
  return (
    <RouteGuard>
      <div className="min-h-screen bg-background text-foreground">
        <AppHeader />
        <main className={cn("min-w-0 p-4 lg:p-6", contentClassName)}>{children}</main>
      </div>
    </RouteGuard>
  );
}
