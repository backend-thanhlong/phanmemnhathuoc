"use client";

import { Edit, Eye, MoreHorizontal, PowerOff, Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import {
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { ProductSummary } from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import {
  PRODUCT_PAGE_LABELS,
  PRODUCT_PERMISSIONS,
  PRODUCT_TABLE_COLUMNS,
} from "@/lib/constants/products";
import { EmptyState, LoadingRows, ProductStatusBadge, ProductTypeBadge } from "@/components/products/product-ui";

export function ProductTable({
  items,
  loading,
  onStopSelling,
  onDelete,
}: {
  items: ProductSummary[];
  loading: boolean;
  onStopSelling: (product: ProductSummary) => void;
  onDelete: (product: ProductSummary) => void;
}) {
  const router = useRouter();
  const [actionProductId, setActionProductId] = useState("");
  const canView = hasPermission(PRODUCT_PERMISSIONS.view);
  const canUpdate = hasPermission(PRODUCT_PERMISSIONS.update);
  const canDelete = hasPermission(PRODUCT_PERMISSIONS.delete);
  const canStop = hasPermission(PRODUCT_PERMISSIONS.stopSelling);

  return (
    <TableContainer>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{PRODUCT_TABLE_COLUMNS.code}</TableHead>
            <TableHead className="min-w-56">{PRODUCT_TABLE_COLUMNS.name}</TableHead>
            <TableHead>{PRODUCT_TABLE_COLUMNS.productType}</TableHead>
            <TableHead>{PRODUCT_TABLE_COLUMNS.category}</TableHead>
            <TableHead>{PRODUCT_TABLE_COLUMNS.activeIngredient}</TableHead>
            <TableHead>{PRODUCT_TABLE_COLUMNS.registrationNumber}</TableHead>
            <TableHead>{PRODUCT_TABLE_COLUMNS.manufacturer}</TableHead>
            <TableHead>{PRODUCT_TABLE_COLUMNS.status}</TableHead>
            <TableHead className="w-16 text-right">{PRODUCT_TABLE_COLUMNS.actions}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading ? <LoadingRows columns={9} /> : null}
          {!loading && items.length === 0 ? (
            <TableRow>
              <TableCell colSpan={9}>
                <EmptyState title={PRODUCT_PAGE_LABELS.empty} description="Thử đổi từ khóa tìm kiếm hoặc bộ lọc." />
              </TableCell>
            </TableRow>
          ) : null}
          {!loading
            ? items.map((item) => {
                const stopped = item.status === "stopped";
                const hasActions = canView || canUpdate || canStop || canDelete;
                return (
                  <TableRow key={item.id} className={stopped ? "bg-warning/5" : undefined}>
                    <TableCell className="font-mono text-xs font-semibold">{item.code}</TableCell>
                    <TableCell>
                      <div className="font-medium">{item.name}</div>
                      <div className="mt-1 text-xs text-muted-foreground">{item.base_unit_name || "-"}</div>
                    </TableCell>
                    <TableCell>
                      <ProductTypeBadge type={item.product_type} />
                    </TableCell>
                    <TableCell>{item.category_name || "-"}</TableCell>
                    <TableCell>{item.active_ingredient || "-"}</TableCell>
                    <TableCell>{item.registration_number || "-"}</TableCell>
                    <TableCell>{item.manufacturer_name || "-"}</TableCell>
                    <TableCell>
                      <ProductStatusBadge status={item.status} />
                    </TableCell>
                    <TableCell className="text-right">
                      {hasActions ? (
                        <DropdownMenu>
                          <DropdownMenuTrigger className="ml-auto">
                            <MoreHorizontal className="h-4 w-4" />
                          </DropdownMenuTrigger>
                          <DropdownMenuContent>
                            {canView ? (
                              <DropdownMenuItem onSelect={() => router.push(`/products/${item.id}`)}>
                                <Eye className="h-4 w-4" />
                                {PRODUCT_PAGE_LABELS.viewDetail}
                              </DropdownMenuItem>
                            ) : null}
                            {canUpdate ? (
                              <DropdownMenuItem onSelect={() => router.push(`/products/${item.id}/edit`)}>
                                <Edit className="h-4 w-4" />
                                {PRODUCT_PAGE_LABELS.edit}
                              </DropdownMenuItem>
                            ) : null}
                            {canStop && !stopped ? (
                              <DropdownMenuItem
                                onSelect={() => {
                                  setActionProductId(item.id);
                                  onStopSelling(item);
                                }}
                              >
                                <PowerOff className="h-4 w-4" />
                                {PRODUCT_PAGE_LABELS.stopSelling}
                              </DropdownMenuItem>
                            ) : null}
                            {canDelete ? (
                              <DropdownMenuItem
                                className="text-danger"
                                disabled={actionProductId === item.id}
                                onSelect={() => {
                                  setActionProductId(item.id);
                                  onDelete(item);
                                }}
                              >
                                <Trash2 className="h-4 w-4" />
                                {PRODUCT_PAGE_LABELS.delete}
                              </DropdownMenuItem>
                            ) : null}
                          </DropdownMenuContent>
                        </DropdownMenu>
                      ) : (
                        <Button type="button" variant="ghost" size="icon" disabled>
                          <MoreHorizontal className="h-4 w-4" />
                        </Button>
                      )}
                    </TableCell>
                  </TableRow>
                );
              })
            : null}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
