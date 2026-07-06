import {
  BadgeDollarSign,
  Boxes,
  Building2,
  CircleDollarSign,
  ClipboardPlus,
  FileText,
  LayoutDashboard,
  Pill,
  Settings,
  ShieldCheck,
  ShoppingCart,
  Tags,
  Truck,
  Users,
  Warehouse,
  type LucideIcon,
} from "lucide-react";

import { INVENTORY_PERMISSIONS } from "@/lib/constants/inventory";
import { PRODUCT_PERMISSIONS } from "@/lib/constants/products";

export type DashboardNavItem = {
  label: string;
  href?: string;
  icon: LucideIcon;
  systemOnly?: boolean;
  permission?: string;
  children?: DashboardNavItem[];
};

export const DASHBOARD_NAV_ITEMS: DashboardNavItem[] = [
  { label: "Tổng quan", icon: LayoutDashboard, href: "/dashboard" },
  { label: "Bán hàng", icon: ShoppingCart, href: "/pos", permission: "sales.create" },
  {
    label: "Danh mục",
    icon: Tags,
    children: [
      { label: "Thuốc & Hàng hóa", icon: Pill, href: "/products", permission: PRODUCT_PERMISSIONS.view },
      { label: "Danh mục thuốc", icon: Tags, href: "/products/categories", permission: PRODUCT_PERMISSIONS.view },
      { label: "Bảng giá", icon: BadgeDollarSign, href: "/products/prices", permission: PRODUCT_PERMISSIONS.managePrice },
    ],
  },
  {
    label: "Quản lý Kho",
    icon: Boxes,
    children: [
      { label: "Nhà cung cấp", icon: Truck, href: "/suppliers", permission: INVENTORY_PERMISSIONS.suppliersView },
      { label: "Nhập hàng", icon: ClipboardPlus, href: "/purchases", permission: INVENTORY_PERMISSIONS.purchasesView },
      { label: "Quản lý Kho", icon: Warehouse, href: "/inventory", permission: INVENTORY_PERMISSIONS.reportsInventory },
    ],
  },
  { label: "Đơn thuốc", icon: ClipboardPlus },
  { label: "Khách hàng", icon: Users },
  { label: "Thu chi", icon: CircleDollarSign },
  { label: "Báo cáo", icon: FileText },
  { label: "System", icon: ShieldCheck, href: "/system", systemOnly: true },
  { label: "Nhà thuốc", icon: Building2, href: "/system/pharmacies", systemOnly: true },
  { label: "Thiết lập", icon: Settings, href: "/account/settings" },
];
