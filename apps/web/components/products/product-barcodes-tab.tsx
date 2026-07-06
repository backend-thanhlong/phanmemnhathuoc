"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Edit, Loader2, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { BooleanBadge, EmptyState, ErrorState, LoadingRows } from "@/components/products/product-ui";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FormField, FormGrid, FormLabel, FormMessage, RequiredMark } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useToast } from "@/components/ui/toast";
import {
  createProductBarcode,
  deleteProductBarcode,
  listProductBarcodes,
  listProductUnits,
  type ProductBarcode,
  updateProductBarcode,
} from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRODUCT_PERMISSIONS, PRODUCT_QUERY_KEYS, productErrorMessage } from "@/lib/constants/products";
import { productBarcodeSchema, type ProductBarcodeValues } from "@/lib/schemas/products";

export function ProductBarcodesTab({ productId }: { productId: string }) {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const canManage = hasPermission(PRODUCT_PERMISSIONS.manageBarcode);
  const [editing, setEditing] = useState<ProductBarcode | null>(null);
  const [open, setOpen] = useState(false);
  const barcodes = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.barcodes(productId),
    queryFn: () => listProductBarcodes(productId),
  });
  const units = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.units(productId),
    queryFn: () => listProductUnits(productId),
  });
  const unitName = new Map(units.data?.map((unit) => [unit.id, unit.unit_name]) ?? []);
  const saveMutation = useMutation({
    mutationFn: (values: ProductBarcodeValues) =>
      editing
        ? updateProductBarcode(productId, editing.id, {
            code: values.code,
            product_unit_id: values.product_unit_id || undefined,
            is_default: values.is_default,
          })
        : createProductBarcode(productId, {
            code: values.code,
            product_unit_id: values.product_unit_id || undefined,
            is_default: values.is_default,
          }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.barcodes(productId) });
      setOpen(false);
      setEditing(null);
      toast({ title: "Đã lưu mã vạch", tone: "success" });
    },
    onError: (error) => toast({ title: "Không lưu được mã vạch", description: productErrorMessage(error), tone: "danger" }),
  });
  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteProductBarcode(productId, id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.barcodes(productId) });
      toast({ title: "Đã xóa mã vạch", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xóa được mã vạch", description: productErrorMessage(error), tone: "danger" }),
  });

  if (barcodes.isError) {
    return <ErrorState error={barcodes.error} onRetry={() => void barcodes.refetch()} />;
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        {canManage ? (
          <Button type="button" onClick={() => { setEditing(null); setOpen(true); }}>
            <Plus className="h-4 w-4" />
            Thêm mã vạch
          </Button>
        ) : null}
      </div>
      <div className="overflow-x-auto rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Mã vạch</TableHead>
              <TableHead>Đơn vị tính</TableHead>
              <TableHead>Mặc định</TableHead>
              <TableHead className="text-right">Thao tác</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {barcodes.isLoading ? <LoadingRows columns={4} /> : null}
            {!barcodes.isLoading && barcodes.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={4}>
                  <EmptyState title="Chưa có mã vạch" />
                </TableCell>
              </TableRow>
            ) : null}
            {barcodes.data?.map((barcode) => (
              <TableRow key={barcode.id}>
                <TableCell className="font-mono font-semibold">{barcode.code}</TableCell>
                <TableCell>{barcode.product_unit_id ? unitName.get(barcode.product_unit_id) ?? barcode.product_unit_id : "-"}</TableCell>
                <TableCell><BooleanBadge value={barcode.is_default} /></TableCell>
                <TableCell className="text-right">
                  {canManage ? (
                    <div className="flex justify-end gap-2">
                      <Button type="button" variant="outline" size="sm" onClick={() => { setEditing(barcode); setOpen(true); }}>
                        <Edit className="h-4 w-4" />
                      </Button>
                      <Button type="button" variant="outline" size="sm" onClick={() => deleteMutation.mutate(barcode.id)}>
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
      <BarcodeDialog
        open={open}
        loading={saveMutation.isPending}
        barcode={editing}
        units={units.data ?? []}
        onOpenChange={setOpen}
        onSubmit={(values) => saveMutation.mutate(values)}
      />
    </div>
  );
}

function BarcodeDialog({
  open,
  loading,
  barcode,
  units,
  onOpenChange,
  onSubmit,
}: {
  open: boolean;
  loading: boolean;
  barcode: ProductBarcode | null;
  units: { id: string; unit_name: string }[];
  onOpenChange: (open: boolean) => void;
  onSubmit: (values: ProductBarcodeValues) => void;
}) {
  const form = useForm<ProductBarcodeValues>({
    resolver: zodResolver(productBarcodeSchema),
    values: {
      code: barcode?.code ?? "",
      product_unit_id: barcode?.product_unit_id ?? "",
      is_default: barcode?.is_default ?? false,
    },
  });
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{barcode ? "Sửa mã vạch" : "Thêm mã vạch"}</DialogTitle>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit(onSubmit)}>
          <FormGrid>
            <FormField>
              <FormLabel>
                Mã vạch
                <RequiredMark />
              </FormLabel>
              <Input {...form.register("code")} />
              <FormMessage>{form.formState.errors.code?.message}</FormMessage>
            </FormField>
            <FormField>
              <FormLabel>Đơn vị tính</FormLabel>
              <Select {...form.register("product_unit_id")}>
                <option value="">Không gắn đơn vị</option>
                {units.map((unit) => (
                  <option key={unit.id} value={unit.id}>{unit.unit_name}</option>
                ))}
              </Select>
            </FormField>
          </FormGrid>
          <label className="flex items-center justify-between rounded-md border px-3 py-2 text-sm">
            Mã vạch mặc định
            <Switch checked={form.watch("is_default")} onCheckedChange={(checked) => form.setValue("is_default", checked)} />
          </label>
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
