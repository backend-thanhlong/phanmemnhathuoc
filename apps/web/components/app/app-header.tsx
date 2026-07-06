"use client";

import { Building2, ChevronDown, ShieldCheck, Stethoscope } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { LogoutButton } from "@/components/auth/logout-button";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { DASHBOARD_NAV_ITEMS, type DashboardNavItem } from "@/lib/constants/navigation";
import { ROLE_LABELS } from "@/lib/constants/status";
import { useAuthStore } from "@/lib/auth/store";
import { cn } from "@/lib/utils";

export function AppHeader() {
  const pathname = usePathname();
  const tenant = useAuthStore((state) => state.tenant);
  const branches = useAuthStore((state) => state.branches);
  const activeBranchId = useAuthStore((state) => state.activeBranchId);
  const roles = useAuthStore((state) => state.roles);
  const permissions = useAuthStore((state) => state.permissions);

  const tenantName = tenant?.name ?? "Nhà thuốc";
  const activeBranch = branches.find((branch) => branch.id === activeBranchId);
  const branchName = activeBranch?.name ?? branches[0]?.name ?? "Chi nhánh";
  const roleLabel = roles.length > 0 ? roles.map((role) => ROLE_LABELS[role] ?? role).join(", ") : "Tài khoản";
  const isSystemAdmin = tenant?.code === "SYSTEM" && roles.includes("SUPER_ADMIN");
  const visibleNavItems = DASHBOARD_NAV_ITEMS.map((item) => ({
    ...item,
    children: item.children?.filter((child) => canShowNavItem(child, permissions, isSystemAdmin)),
  })).filter((item) => canShowNavItem(item, permissions, isSystemAdmin) && (!item.children || item.children.length > 0));

  return (
    <header className="sticky top-0 z-20 border-b bg-background/95 backdrop-blur">
      <div className="flex min-h-16 items-center gap-4 px-4 lg:px-6">
        <div className="flex min-w-0 shrink-0 items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <Stethoscope className="h-5 w-5" />
          </div>
          <div className="hidden min-w-0 sm:block">
            <div className="max-w-48 truncate text-sm font-semibold" title={tenantName}>
              {tenantName}
            </div>
          </div>
        </div>

        <div className="min-w-0 flex-1" />

        <Button variant="outline" className="hidden max-w-56 shrink-0 md:inline-flex">
          <Building2 className="h-4 w-4" />
          <span className="truncate">{branchName}</span>
        </Button>
        <LogoutButton />
      </div>

      <div className="border-t border-sky-800 bg-sky-700">
        <div className="flex items-center gap-2 overflow-x-auto px-4 py-2 lg:px-6">
          {visibleNavItems.map((item) => (
            <HeaderNavItem key={item.label} item={item} pathname={pathname} />
          ))}
          <div className="ml-auto hidden max-w-80 shrink-0 items-center gap-2 rounded-md border border-white/20 bg-white/10 px-3 py-2 text-xs text-white/85 xl:flex">
            <ShieldCheck className="h-4 w-4 shrink-0 text-white" />
            <span className="truncate">Quyền: {roleLabel}</span>
          </div>
        </div>
      </div>
    </header>
  );
}

function HeaderNavItem({
  item,
  pathname,
}: {
  item: DashboardNavItem;
  pathname: string;
}) {
  const router = useRouter();
  const isActive = item.children?.some((child) => isNavActive(pathname, child.href)) ?? isNavActive(pathname, item.href);
  const className = cn(
    "inline-flex h-10 shrink-0 items-center gap-2 rounded-md px-3 text-sm font-medium transition-colors",
    isActive ? "bg-white text-sky-700" : "text-white/90 hover:bg-white/10 hover:text-white",
  );
  const content = (
    <>
      <item.icon className="h-4 w-4" />
      {item.label}
    </>
  );

  if (item.children?.length) {
    return (
      <DropdownMenu>
        <DropdownMenuTrigger className={className}>
          {content}
          <ChevronDown className="h-4 w-4" />
        </DropdownMenuTrigger>
        <DropdownMenuContent className="min-w-56">
          {item.children.map((child) => (
            <DropdownMenuItem key={child.label} onSelect={() => child.href && router.push(child.href)}>
              <child.icon className="h-4 w-4" />
              {child.label}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>
    );
  }

  return item.href ? (
    <Link href={item.href} className={className}>
      {content}
    </Link>
  ) : (
    <button type="button" className={className}>
      {content}
    </button>
  );
}

function canShowNavItem(item: DashboardNavItem, permissions: string[], isSystemAdmin: boolean) {
  if (item.systemOnly && !isSystemAdmin) {
    return false;
  }
  if (item.permission && !permissions.includes(item.permission)) {
    return false;
  }
  return true;
}

export function isNavActive(pathname: string, href?: string) {
  if (!href) {
    return false;
  }
  if (href === "/dashboard" || href === "/system") {
    return pathname === href;
  }
  return pathname.startsWith(href);
}
