# Danh muc navigation design

Date: 2026-07-06

## Scope

Add a top-level dashboard menu named `Danh mục` and move the current `Thuốc & Hàng hóa` item into that dropdown. Add two more dropdown items: `Danh mục thuốc` and `Bảng giá`.

## Navigation

The dashboard navigation will use the existing `DASHBOARD_NAV_ITEMS` structure and the existing header dropdown behavior.

Dropdown structure:

- `Danh mục`
- `Thuốc & Hàng hóa` -> `/products`
- `Danh mục thuốc` -> `/products/categories`
- `Bảng giá` -> `/products/prices`

The `Danh mục` parent will have no direct route. It is visible only when at least one permitted child is visible.

## Permissions

Use the existing product permissions:

- `Thuốc & Hàng hóa`: `PRODUCT_PERMISSIONS.view`
- `Danh mục thuốc`: `PRODUCT_PERMISSIONS.view`
- `Bảng giá`: `PRODUCT_PERMISSIONS.managePrice`

This keeps price-management visibility narrower than general product catalog visibility.

## Pages

Create minimal dashboard pages for:

- `/products/categories`
- `/products/prices`

These pages should follow the existing app layout style and avoid calling new API endpoints.

`/products/categories` will show:

- Page title: `Danh mục thuốc`
- Short description: `Quản lý nhóm thuốc và phân loại hàng hóa.`
- Empty state text: `Chưa có chức năng quản lý danh mục thuốc chi tiết.`

`/products/prices` will show:

- Page title: `Bảng giá`
- Short description: `Theo dõi và quản lý giá bán theo sản phẩm.`
- Empty state text: `Giá bán hiện được quản lý trong chi tiết từng sản phẩm.`

## Testing

Run frontend checks available in `apps/web`, at minimum the lint command if configured. Also inspect the changed files for TypeScript import issues.
