"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Edit, History, Loader2, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { EmptyState, ErrorState, LoadingRows, MoneyText } from "@/components/products/product-ui";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FormField, FormGrid, FormLabel, FormMessage, RequiredMark } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useToast } from "@/components/ui/toast";
import {
  createProductPrice,
  deleteProductPrice,
  listProductPriceHistory,
  listProductPrices,
  listProductUnits,
  type ProductPrice,
  type ProductPricePayload,
  updateProductPrice,
} from "@/lib/api/products";
import { useAuthStore, hasPermission } from "@/lib/auth/store";
import { PRICE_TYPE_LABELS, PRICE_TYPES, PRODUCT_PERMISSIONS, PRODUCT_QUERY_KEYS, productErrorMessage } from "@/lib/constants/products";
import { productPriceSchema, type ProductPriceValues } from "@/lib/schemas/products";
import { formatDateVN } from "@/lib/utils";

export function ProductPricesTab({ productId }: { productId: string }) {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const branches = useAuthStore((state) => state.branches);
  const canManage = hasPermission(PRODUCT_PERMISSIONS.managePrice);
  const [editing, setEditing] = useState<ProductPrice | null>(null);
  const [open, setOpen] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  const prices = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.prices(productId),
    queryFn: () => listProductPrices(productId),
  });
  const units = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.units(productId),
    queryFn: () => listProductUnits(productId),
  });
  const history = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.priceHistory(productId),
    queryFn: () => listProductPriceHistory(productId),
    enabled: historyOpen,
  });
  const unitName = new Map(units.data?.map((unit) => [unit.id, unit.unit_name]) ?? []);
  const branchName = new Map(branches.map((branch) => [branch.id, branch.name]));
  const saveMutation = useMutation({
    mutationFn: (values: ProductPriceValues) => {
      const payload: ProductPricePayload = {
        branch_id: values.branch_id || undefined,
        product_unit_id: values.product_unit_id,
        price_type: values.price_type,
        price: values.price,
        currency: values.currency || "VND",
        starts_at: toApiDateTime(values.starts_at),
        ends_at: values.ends_at ? toApiDateTime(values.ends_at) : undefined,
        reason: values.reason || undefined,
      };
      return editing ? updateProductPrice(productId, editing.id, payload) : createProductPrice(productId, payload);
    },
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.prices(productId) }),
        queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.priceHistory(productId) }),
      ]);
      setOpen(false);
      setEditing(null);
      toast({ title: "Đã lưu giá bán", tone: "success" });
    },
    onError: (error) => toast({ title: "Không lưu được giá bán", description: productErrorMessage(error), tone: "danger" }),
  });
  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteProductPrice(productId, id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.prices(productId) });
      toast({ title: "Đã xóa giá bán", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xóa được giá bán", description: productErrorMessage(error), tone: "danger" }),
  });

  if (prices.isError) {
    return <ErrorState error={prices.error} onRetry={() => void prices.refetch()} />;
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-end gap-2">
        <Button type="button" variant="outline" onClick={() => setHistoryOpen(true)}>
          <History className="h-4 w-4" />
          Lịch sử giá
        </Button>
        {canManage ? (
          <Button type="button" onClick={() => { setEditing(null); setOpen(true); }}>
            <Plus className="h-4 w-4" />
            Thêm giá
          </Button>
        ) : null}
      </div>
      <div className="overflow-x-auto rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Đơn vị tính</TableHead>
              <TableHead>Loại giá</TableHead>
              <TableHead>Chi nhánh</TableHead>
              <TableHead>Giá bán</TableHead>
              <TableHead>Ngày hiệu lực</TableHead>
              <TableHead>Ngày hết hiệu lực</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="text-right">Thao tác</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {prices.isLoading ? <LoadingRows columns={8} /> : null}
            {!prices.isLoading && prices.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={8}>
                  <EmptyState title="Chưa có giá bán" />
                </TableCell>
              </TableRow>
            ) : null}
            {prices.data?.map((price) => (
              <TableRow key={price.id}>
                <TableCell>{unitName.get(price.product_unit_id) ?? price.product_unit_id}</TableCell>
                <TableCell>{PRICE_TYPE_LABELS[price.price_type as keyof typeof PRICE_TYPE_LABELS] ?? price.price_type}</TableCell>
                <TableCell>{price.branch_id ? branchName.get(price.branch_id) ?? price.branch_id : "Toàn nhà thuốc"}</TableCell>
                <TableCell><MoneyText value={price.price} /></TableCell>
                <TableCell>{price.starts_at ? formatDateVN(price.starts_at) : "-"}</TableCell>
                <TableCell>{price.ends_at ? formatDateVN(price.ends_at) : "-"}</TableCell>
                <TableCell>{isCurrent(price) ? "Đang hiệu lực" : "Không hiệu lực"}</TableCell>
                <TableCell className="text-right">
                  {canManage ? (
                    <div className="flex justify-end gap-2">
                      <Button type="button" variant="outline" size="sm" onClick={() => { setEditing(price); setOpen(true); }}>
                        <Edit className="h-4 w-4" />
                      </Button>
                      <Button type="button" variant="outline" size="sm" onClick={() => deleteMutation.mutate(price.id)}>
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>
                  ) : null}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
      <PriceDialog
        open={open}
        loading={saveMutation.isPending}
        price={editing}
        units={units.data ?? []}
        branches={branches}
        onOpenChange={setOpen}
        onSubmit={(values) => saveMutation.mutate(values)}
      />
      <Dialog open={historyOpen} onOpenChange={setHistoryOpen}>
        <DialogContent className="max-w-4xl">
          <DialogHeader>
            <DialogTitle>Lịch sử thay đổi giá</DialogTitle>
          </DialogHeader>
          <div className="max-h-96 overflow-auto rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Thời gian</TableHead>
                  <TableHead>Loại giá</TableHead>
                  <TableHead>Giá cũ</TableHead>
                  <TableHead>Giá mới</TableHead>
                  <TableHead>Lý do</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {history.isLoading ? <LoadingRows columns={5} /> : null}
                {history.data?.map((item) => (
                  <TableRow key={item.id}>
                    <TableCell>{item.changed_at ? formatDateVN(item.changed_at) : "-"}</TableCell>
                    <TableCell>{PRICE_TYPE_LABELS[item.price_type as keyof typeof PRICE_TYPE_LABELS] ?? item.price_type}</TableCell>
                    <TableCell><MoneyText value={item.old_price} /></TableCell>
                    <TableCell><MoneyText value={item.new_price} /></TableCell>
                    <TableCell>{item.reason || "-"}</TableCell>
                  </TableRow>
                ))}
                {!history.isLoading && history.data?.length === 0 ? (
                  <TableRow><TableCell colSpan={5}><EmptyState title="Chưa có lịch sử giá" /></TableCell></TableRow>
                ) : null}
              </TableBody>
            </Table>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

function PriceDialog({
  open,
  loading,
  price,
  units,
  branches,
  onOpenChange,
  onSubmit,
}: {
  open: boolean;
  loading: boolean;
  price: ProductPrice | null;
  units: { id: string; unit_name: string }[];
  branches: { id: string; name: string }[];
  onOpenChange: (open: boolean) => void;
  onSubmit: (values: ProductPriceValues) => void;
}) {
  const firstUnitId = units[0]?.id ?? "";
  const form = useForm<ProductPriceValues>({
    resolver: zodResolver(productPriceSchema),
    values: {
      branch_id: price?.branch_id ?? "",
      product_unit_id: price?.product_unit_id ?? firstUnitId,
      price_type: (price?.price_type as keyof typeof PRICE_TYPE_LABELS) ?? PRICE_TYPES.RETAIL,
      price: price?.price ?? "0",
      currency: price?.currency ?? "VND",
      starts_at: toDateInput(price?.starts_at) || new Date().toISOString().slice(0, 10),
      ends_at: toDateInput(price?.ends_at),
      reason: "",
    },
  });
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{price ? "Sửa giá bán" : "Thêm giá bán"}</DialogTitle>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit(onSubmit)}>
          <FormGrid>
            <FormField>
              <FormLabel>
                Đơn vị tính
                <RequiredMark />
              </FormLabel>
              <Select {...form.register("product_unit_id")}>
                {units.map((unit) => <option key={unit.id} value={unit.id}>{unit.unit_name}</option>)}
              </Select>
              <FormMessage>{form.formState.errors.product_unit_id?.message}</FormMessage>
            </FormField>
            <FormField>
              <FormLabel>
                Loại giá
                <RequiredMark />
              </FormLabel>
              <Select {...form.register("price_type")}>
                {Object.values(PRICE_TYPES).map((type) => <option key={type} value={type}>{PRICE_TYPE_LABELS[type]}</option>)}
              </Select>
            </FormField>
            <FormField>
              <FormLabel>Chi nhánh</FormLabel>
              <Select {...form.register("branch_id")}>
                <option value="">Toàn nhà thuốc</option>
                {branches.map((branch) => <option key={branch.id} value={branch.id}>{branch.name}</option>)}
              </Select>
            </FormField>
            <FormField>
              <FormLabel>
                Giá bán
                <RequiredMark />
              </FormLabel>
              <Input {...form.register("price")} />
              <FormMessage>{form.formState.errors.price?.message}</FormMessage>
            </FormField>
            <FormField>
              <FormLabel>
                Ngày hiệu lực
                <RequiredMark />
              </FormLabel>
              <Input type="date" {...form.register("starts_at")} />
              <FormMessage>{form.formState.errors.starts_at?.message}</FormMessage>
            </FormField>
            <FormField>
              <FormLabel>Ngày hết hiệu lực</FormLabel>
              <Input type="date" {...form.register("ends_at")} />
              <FormMessage>{form.formState.errors.ends_at?.message}</FormMessage>
            </FormField>
          </FormGrid>
          <FormField>
            <FormLabel>Lý do thay đổi</FormLabel>
            <Input {...form.register("reason")} />
          </FormField>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={loading}>Hủy</Button>
            <Button type="submit" disabled={loading}>{loading ? <Loader2 className="h-4 w-4 animate-spin" /> : null}Lưu</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function isCurrent(price: ProductPrice) {
  const now = Date.now();
  const starts = price.starts_at ? new Date(price.starts_at).getTime() : 0;
  const ends = price.ends_at ? new Date(price.ends_at).getTime() : Number.POSITIVE_INFINITY;
  return starts <= now && now <= ends;
}

function toDateInput(value?: string) {
  return value ? value.slice(0, 10) : "";
}

function toApiDateTime(value: string) {
  const trimmed = value.trim();
  if (!trimmed) {
    return trimmed;
  }
  if (trimmed.includes("T")) {
    return trimmed;
  }
  return `${trimmed}T00:00:00Z`;
}
