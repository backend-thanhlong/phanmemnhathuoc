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
import { Textarea } from "@/components/ui/textarea";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useToast } from "@/components/ui/toast";
import {
  createProductLocation,
  deleteProductLocation,
  listProductLocations,
  type ProductLocation,
  updateProductLocation,
} from "@/lib/api/products";
import { hasPermission, useAuthStore } from "@/lib/auth/store";
import { PRODUCT_PERMISSIONS, PRODUCT_QUERY_KEYS, productErrorMessage } from "@/lib/constants/products";
import { productLocationSchema, type ProductLocationValues } from "@/lib/schemas/products";

export function ProductLocationsTab({ productId }: { productId: string }) {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const branches = useAuthStore((state) => state.branches);
  const canManage = hasPermission(PRODUCT_PERMISSIONS.manageLocation);
  const [editing, setEditing] = useState<ProductLocation | null>(null);
  const [open, setOpen] = useState(false);
  const locations = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.locations(productId),
    queryFn: () => listProductLocations(productId),
  });
  const branchName = new Map(branches.map((branch) => [branch.id, branch.name]));
  const saveMutation = useMutation({
    mutationFn: (values: ProductLocationValues) =>
      editing
        ? updateProductLocation(productId, editing.id, values)
        : createProductLocation(productId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.locations(productId) });
      setOpen(false);
      setEditing(null);
      toast({ title: "Đã lưu vị trí", tone: "success" });
    },
    onError: (error) => toast({ title: "Không lưu được vị trí", description: productErrorMessage(error), tone: "danger" }),
  });
  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteProductLocation(productId, id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.locations(productId) });
      toast({ title: "Đã xóa vị trí", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xóa được vị trí", description: productErrorMessage(error), tone: "danger" }),
  });

  if (locations.isError) {
    return <ErrorState error={locations.error} onRetry={() => void locations.refetch()} />;
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        {canManage ? (
          <Button type="button" onClick={() => { setEditing(null); setOpen(true); }}>
            <Plus className="h-4 w-4" />
            Thêm vị trí
          </Button>
        ) : null}
      </div>
      <div className="overflow-x-auto rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Chi nhánh</TableHead>
              <TableHead>Kệ/tủ/ngăn</TableHead>
              <TableHead>Ghi chú</TableHead>
              <TableHead>Mặc định</TableHead>
              <TableHead className="text-right">Thao tác</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {locations.isLoading ? <LoadingRows columns={5} /> : null}
            {!locations.isLoading && locations.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5}><EmptyState title="Chưa có vị trí lưu trữ" /></TableCell>
              </TableRow>
            ) : null}
            {locations.data?.map((location) => (
              <TableRow key={location.id}>
                <TableCell>{branchName.get(location.branch_id) ?? location.branch_id}</TableCell>
                <TableCell className="font-medium">{location.location_name}</TableCell>
                <TableCell>{location.note || "-"}</TableCell>
                <TableCell><BooleanBadge value={location.is_default} /></TableCell>
                <TableCell className="text-right">
                  {canManage ? (
                    <div className="flex justify-end gap-2">
                      <Button type="button" variant="outline" size="sm" onClick={() => { setEditing(location); setOpen(true); }}>
                        <Edit className="h-4 w-4" />
                      </Button>
                      <Button type="button" variant="outline" size="sm" onClick={() => deleteMutation.mutate(location.id)}>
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
      <LocationDialog
        open={open}
        loading={saveMutation.isPending}
        location={editing}
        branches={branches}
        onOpenChange={setOpen}
        onSubmit={(values) => saveMutation.mutate(values)}
      />
    </div>
  );
}

function LocationDialog({
  open,
  loading,
  location,
  branches,
  onOpenChange,
  onSubmit,
}: {
  open: boolean;
  loading: boolean;
  location: ProductLocation | null;
  branches: { id: string; name: string }[];
  onOpenChange: (open: boolean) => void;
  onSubmit: (values: ProductLocationValues) => void;
}) {
  const form = useForm<ProductLocationValues>({
    resolver: zodResolver(productLocationSchema),
    values: {
      branch_id: location?.branch_id ?? branches[0]?.id ?? "",
      location_name: location?.location_name ?? "",
      note: location?.note ?? "",
      is_default: location?.is_default ?? false,
    },
  });
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{location ? "Sửa vị trí" : "Thêm vị trí"}</DialogTitle>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit(onSubmit)}>
          <FormGrid>
            <FormField>
              <FormLabel>
                Chi nhánh
                <RequiredMark />
              </FormLabel>
              <Select {...form.register("branch_id")}>
                {branches.map((branch) => <option key={branch.id} value={branch.id}>{branch.name}</option>)}
              </Select>
              <FormMessage>{form.formState.errors.branch_id?.message}</FormMessage>
            </FormField>
            <FormField>
              <FormLabel>
                Kệ/tủ/ngăn
                <RequiredMark />
              </FormLabel>
              <Input {...form.register("location_name")} />
              <FormMessage>{form.formState.errors.location_name?.message}</FormMessage>
            </FormField>
          </FormGrid>
          <FormField>
            <FormLabel>Ghi chú</FormLabel>
            <Textarea {...form.register("note")} />
          </FormField>
          <label className="flex items-center justify-between rounded-md border px-3 py-2 text-sm">
            Vị trí mặc định
            <Switch checked={form.watch("is_default")} onCheckedChange={(checked) => form.setValue("is_default", checked)} />
          </label>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={loading}>Hủy</Button>
            <Button type="submit" disabled={loading}>{loading ? <Loader2 className="h-4 w-4 animate-spin" /> : null}Lưu</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
