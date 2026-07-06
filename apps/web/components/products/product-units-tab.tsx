"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Edit, Loader2, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { BooleanBadge, EmptyState, ErrorState, LoadingRows } from "@/components/products/product-ui";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { FormField, FormGrid, FormLabel, FormMessage, RequiredMark } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useToast } from "@/components/ui/toast";
import {
  createProductUnit,
  deleteProductUnit,
  listProductUnits,
  type ProductUnit,
  type ProductUnitPayload,
  updateProductUnit,
} from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRODUCT_PERMISSIONS, PRODUCT_QUERY_KEYS, productErrorMessage } from "@/lib/constants/products";
import { productUnitSchema, type ProductUnitValues } from "@/lib/schemas/products";

export function ProductUnitsTab({ productId }: { productId: string }) {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const canManage = hasPermission(PRODUCT_PERMISSIONS.manageUnit);
  const [editing, setEditing] = useState<ProductUnit | null>(null);
  const [open, setOpen] = useState(false);
  const query = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.units(productId),
    queryFn: () => listProductUnits(productId),
  });
  const mutation = useMutation({
    mutationFn: (values: ProductUnitValues) => {
      const payload: ProductUnitPayload = {
        code: values.code || undefined,
        unit_name: values.unit_name,
        factor_to_base: values.factor_to_base,
        is_base: values.is_base,
        is_purchase_unit: values.is_purchase_unit,
        is_sale_unit: values.is_sale_unit,
      };
      return editing ? updateProductUnit(productId, editing.id, payload) : createProductUnit(productId, payload);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.units(productId) });
      setOpen(false);
      setEditing(null);
      toast({ title: "Đã lưu đơn vị tính", tone: "success" });
    },
    onError: (error) => toast({ title: "Không lưu được đơn vị", description: productErrorMessage(error), tone: "danger" }),
  });
  const deleteMutation = useMutation({
    mutationFn: (unitId: string) => deleteProductUnit(productId, unitId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.units(productId) });
      toast({ title: "Đã xóa đơn vị", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xóa được đơn vị", description: productErrorMessage(error), tone: "danger" }),
  });

  if (query.isError) {
    return <ErrorState error={query.error} onRetry={() => void query.refetch()} />;
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        {canManage ? (
          <Button type="button" onClick={() => { setEditing(null); setOpen(true); }}>
            <Plus className="h-4 w-4" />
            Thêm đơn vị
          </Button>
        ) : null}
      </div>
      <div className="overflow-x-auto rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Tên đơn vị</TableHead>
              <TableHead>Mã</TableHead>
              <TableHead>Đơn vị cơ sở</TableHead>
              <TableHead>Hệ số về cơ sở</TableHead>
              <TableHead>Đơn vị bán</TableHead>
              <TableHead>Đơn vị nhập</TableHead>
              <TableHead className="text-right">Thao tác</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {query.isLoading ? <LoadingRows columns={7} /> : null}
            {!query.isLoading && query.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={7}>
                  <EmptyState title="Chưa có đơn vị tính" />
                </TableCell>
              </TableRow>
            ) : null}
            {query.data?.map((unit) => (
              <TableRow key={unit.id}>
                <TableCell className="font-medium">{unit.unit_name}</TableCell>
                <TableCell>{unit.code || "-"}</TableCell>
                <TableCell><BooleanBadge value={unit.is_base} /></TableCell>
                <TableCell>{unit.factor_to_base}</TableCell>
                <TableCell><BooleanBadge value={unit.is_sale_unit} /></TableCell>
                <TableCell><BooleanBadge value={unit.is_purchase_unit} /></TableCell>
                <TableCell className="text-right">
                  {canManage ? (
                    <div className="flex justify-end gap-2">
                      <Button type="button" variant="outline" size="sm" onClick={() => { setEditing(unit); setOpen(true); }}>
                        <Edit className="h-4 w-4" />
                      </Button>
                      <Button type="button" variant="outline" size="sm" onClick={() => deleteMutation.mutate(unit.id)}>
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
      <UnitDialog
        open={open}
        loading={mutation.isPending}
        unit={editing}
        onOpenChange={setOpen}
        onSubmit={(values) => mutation.mutate(values)}
      />
    </div>
  );
}

function UnitDialog({
  open,
  loading,
  unit,
  onOpenChange,
  onSubmit,
}: {
  open: boolean;
  loading: boolean;
  unit: ProductUnit | null;
  onOpenChange: (open: boolean) => void;
  onSubmit: (values: ProductUnitValues) => void;
}) {
  const form = useForm<ProductUnitValues>({
    resolver: zodResolver(productUnitSchema),
    values: {
      code: unit?.code ?? "",
      unit_name: unit?.unit_name ?? "",
      factor_to_base: unit?.factor_to_base ?? "1",
      is_base: unit?.is_base ?? false,
      is_purchase_unit: unit?.is_purchase_unit ?? false,
      is_sale_unit: unit?.is_sale_unit ?? false,
    },
  });
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{unit ? "Sửa đơn vị" : "Thêm đơn vị"}</DialogTitle>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit(onSubmit)}>
          <FormGrid>
            <FormField>
              <FormLabel>
                Tên đơn vị
                <RequiredMark />
              </FormLabel>
              <Input {...form.register("unit_name")} />
              <FormMessage>{form.formState.errors.unit_name?.message}</FormMessage>
            </FormField>
            <FormField>
              <FormLabel>Mã đơn vị</FormLabel>
              <Input {...form.register("code")} />
            </FormField>
            <FormField>
              <FormLabel>
                Hệ số quy đổi
                <RequiredMark />
              </FormLabel>
              <Input {...form.register("factor_to_base")} />
              <FormMessage>{form.formState.errors.factor_to_base?.message}</FormMessage>
            </FormField>
          </FormGrid>
          <div className="grid gap-3 md:grid-cols-3">
            <SwitchLine label="Đơn vị cơ sở" checked={form.watch("is_base")} onChange={(checked) => form.setValue("is_base", checked)} />
            <SwitchLine label="Đơn vị bán" checked={form.watch("is_sale_unit")} onChange={(checked) => form.setValue("is_sale_unit", checked)} />
            <SwitchLine label="Đơn vị nhập" checked={form.watch("is_purchase_unit")} onChange={(checked) => form.setValue("is_purchase_unit", checked)} />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={loading}>
              Hủy
            </Button>
            <Button type="submit" disabled={loading}>
              {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
              Lưu
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function SwitchLine({ label, checked, onChange }: { label: string; checked: boolean; onChange: (checked: boolean) => void }) {
  return (
    <label className="flex items-center justify-between rounded-md border px-3 py-2 text-sm">
      {label}
      <Switch checked={checked} onCheckedChange={onChange} />
    </label>
  );
}
