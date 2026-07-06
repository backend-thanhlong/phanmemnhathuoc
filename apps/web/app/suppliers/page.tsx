"use client";

import { Edit, Plus, Search, Trash2 } from "lucide-react";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { EmptyState, ErrorState, Field, Money } from "@/components/inventory/inventory-ui";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableContainer, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Textarea } from "@/components/ui/textarea";
import { useToast } from "@/components/ui/toast";
import {
  createSupplier,
  deleteSupplier,
  listSuppliers,
  updateSupplier,
  type Supplier,
  type SupplierPayload,
} from "@/lib/api/inventory";
import { hasPermission } from "@/lib/auth/store";
import {
  INVENTORY_LABELS,
  INVENTORY_PERMISSIONS,
  INVENTORY_QUERY_KEYS,
  SUPPLIER_STATUS_LABELS,
  inventoryErrorMessage,
} from "@/lib/constants/inventory";
import { supplierSchema } from "@/lib/schemas/inventory";

type SupplierFormState = z.infer<typeof supplierSchema>;

const emptySupplier: SupplierFormState = {
  code: "",
  name: "",
  tax_code: "",
  address: "",
  phone: "",
  email: "",
  contact_name: "",
  note: "",
  status: "active",
};

export default function SuppliersPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [page, setPage] = useState(1);
  const [editingSupplier, setEditingSupplier] = useState<Supplier | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const canCreate = hasPermission(INVENTORY_PERMISSIONS.suppliersCreate);
  const canUpdate = hasPermission(INVENTORY_PERMISSIONS.suppliersUpdate);
  const canDelete = hasPermission(INVENTORY_PERMISSIONS.suppliersDelete);

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(timeout);
  }, [search]);

  const params = useMemo(() => ({ search: debouncedSearch, page, page_size: 20 }), [debouncedSearch, page]);
  const suppliers = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.suppliers, params],
    queryFn: () => listSuppliers(params),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteSupplier(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.suppliers });
      toast({ title: "Đã xóa nhà cung cấp", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xóa được nhà cung cấp", description: inventoryErrorMessage(error), tone: "danger" }),
  });

  return (
    <DashboardLayout contentClassName="space-y-5">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-normal">{INVENTORY_LABELS.suppliersTitle}</h1>
          <p className="mt-1 max-w-3xl text-sm text-muted-foreground">{INVENTORY_LABELS.suppliersSubtitle}</p>
        </div>
        {canCreate ? (
          <Button
            type="button"
            onClick={() => {
              setEditingSupplier(null);
              setFormOpen(true);
            }}
          >
            <Plus className="h-4 w-4" />
            {INVENTORY_LABELS.addSupplier}
          </Button>
        ) : null}
      </div>

      <Card>
        <CardContent className="pt-5">
          <div className="relative">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={search}
              onChange={(event) => {
                setPage(1);
                setSearch(event.target.value);
              }}
              placeholder={INVENTORY_LABELS.searchSupplier}
              className="pl-9"
            />
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <div>
            <CardTitle>Danh sách nhà cung cấp</CardTitle>
            <CardDescription>{suppliers.data ? `${suppliers.data.total} nhà cung cấp` : INVENTORY_LABELS.loading}</CardDescription>
          </div>
        </CardHeader>
        <CardContent>
          {suppliers.isError ? (
            <ErrorState error={suppliers.error} onRetry={() => void suppliers.refetch()} />
          ) : suppliers.isLoading ? (
            <EmptyState title={INVENTORY_LABELS.loading} />
          ) : suppliers.data?.data.length ? (
            <TableContainer>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Mã NCC</TableHead>
                    <TableHead>Tên nhà cung cấp</TableHead>
                    <TableHead>Liên hệ</TableHead>
                    <TableHead>Công nợ</TableHead>
                    <TableHead>Trạng thái</TableHead>
                    <TableHead className="text-right">Thao tác</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {suppliers.data.data.map((supplier) => (
                    <TableRow key={supplier.id}>
                      <TableCell className="font-medium">{supplier.code}</TableCell>
                      <TableCell>
                        <Link className="font-medium text-primary hover:underline" href={`/suppliers/${supplier.id}`}>
                          {supplier.name}
                        </Link>
                        <div className="text-xs text-muted-foreground">{supplier.tax_code || supplier.address || "Chưa có thông tin thuế/địa chỉ"}</div>
                      </TableCell>
                      <TableCell>
                        <div>{supplier.contact_name || supplier.phone || "-"}</div>
                        <div className="text-xs text-muted-foreground">{supplier.email || supplier.phone || ""}</div>
                      </TableCell>
                      <TableCell>
                        <Money value={supplier.debt_amount} />
                      </TableCell>
                      <TableCell>
                        <Badge tone={supplier.status === "active" ? "success" : "muted"}>
                          {SUPPLIER_STATUS_LABELS[supplier.status] ?? supplier.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          {canUpdate ? (
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              onClick={() => {
                                setEditingSupplier(supplier);
                                setFormOpen(true);
                              }}
                            >
                              <Edit className="h-4 w-4" />
                              Sửa
                            </Button>
                          ) : null}
                          {canDelete ? (
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              disabled={deleteMutation.isPending}
                              onClick={() => {
                                if (window.confirm(`Xóa mềm nhà cung cấp "${supplier.name}"?`)) {
                                  deleteMutation.mutate(supplier.id);
                                }
                              }}
                            >
                              <Trash2 className="h-4 w-4" />
                              Xóa
                            </Button>
                          ) : null}
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          ) : (
            <EmptyState title={INVENTORY_LABELS.emptySuppliers} />
          )}

          <div className="mt-4 flex items-center justify-between">
            <div className="text-sm text-muted-foreground">
              Trang {suppliers.data?.page ?? page} / {suppliers.data?.total_pages ?? 1}
            </div>
            <div className="flex gap-2">
              <Button type="button" variant="outline" disabled={page <= 1 || suppliers.isLoading} onClick={() => setPage((current) => Math.max(1, current - 1))}>
                Trước
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={suppliers.isLoading || page >= (suppliers.data?.total_pages ?? 1)}
                onClick={() => setPage((current) => current + 1)}
              >
                Sau
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <SupplierDialog
        open={formOpen}
        supplier={editingSupplier}
        onOpenChange={setFormOpen}
        onSaved={async () => {
          await queryClient.invalidateQueries({ queryKey: INVENTORY_QUERY_KEYS.suppliers });
          setFormOpen(false);
          setEditingSupplier(null);
        }}
      />
    </DashboardLayout>
  );
}

function SupplierDialog({
  open,
  supplier,
  onOpenChange,
  onSaved,
}: {
  open: boolean;
  supplier: Supplier | null;
  onOpenChange: (open: boolean) => void;
  onSaved: () => Promise<void>;
}) {
  const { toast } = useToast();
  const [values, setValues] = useState<SupplierFormState>(emptySupplier);
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    if (!open) {
      return;
    }
    setValues(
      supplier
        ? {
            code: supplier.code,
            name: supplier.name,
            tax_code: supplier.tax_code ?? "",
            address: supplier.address ?? "",
            phone: supplier.phone ?? "",
            email: supplier.email ?? "",
            contact_name: supplier.contact_name ?? "",
            note: supplier.note ?? "",
            status: supplier.status === "inactive" ? "inactive" : "active",
          }
        : emptySupplier,
    );
    setErrors({});
  }, [open, supplier]);

  const mutation = useMutation({
    mutationFn: (payload: SupplierPayload) => (supplier ? updateSupplier(supplier.id, payload) : createSupplier(payload)),
    onSuccess: async () => {
      toast({ title: supplier ? "Đã cập nhật nhà cung cấp" : "Đã tạo nhà cung cấp", tone: "success" });
      await onSaved();
    },
    onError: (error) => toast({ title: "Không lưu được nhà cung cấp", description: inventoryErrorMessage(error), tone: "danger" }),
  });

  function setField<K extends keyof SupplierFormState>(key: K, value: SupplierFormState[K]) {
    setValues((current) => ({ ...current, [key]: value }));
  }

  function handleSubmit() {
    const parsed = supplierSchema.safeParse(values);
    if (!parsed.success) {
      setErrors(Object.fromEntries(parsed.error.issues.map((issue) => [issue.path.join("."), issue.message])));
      return;
    }
    mutation.mutate(parsed.data);
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl">
        <DialogHeader>
          <DialogTitle>{supplier ? "Cập nhật nhà cung cấp" : "Thêm nhà cung cấp"}</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 md:grid-cols-2">
          <Field label="Mã nhà cung cấp" required error={errors.code}>
            <Input value={values.code} onChange={(event) => setField("code", event.target.value)} placeholder="VD: NCC-001" />
          </Field>
          <Field label="Tên nhà cung cấp" required error={errors.name}>
            <Input value={values.name} onChange={(event) => setField("name", event.target.value)} />
          </Field>
          <Field label="Mã số thuế" error={errors.tax_code}>
            <Input value={values.tax_code ?? ""} onChange={(event) => setField("tax_code", event.target.value)} />
          </Field>
          <Field label="Trạng thái" error={errors.status}>
            <Select value={values.status} onChange={(event) => setField("status", event.target.value as SupplierFormState["status"])}>
              <option value="active">Đang hợp tác</option>
              <option value="inactive">Ngừng hợp tác</option>
            </Select>
          </Field>
          <Field label="Số điện thoại" error={errors.phone}>
            <Input value={values.phone ?? ""} onChange={(event) => setField("phone", event.target.value)} />
          </Field>
          <Field label="Email" error={errors.email}>
            <Input value={values.email ?? ""} onChange={(event) => setField("email", event.target.value)} />
          </Field>
          <Field label="Người liên hệ" error={errors.contact_name}>
            <Input value={values.contact_name ?? ""} onChange={(event) => setField("contact_name", event.target.value)} />
          </Field>
          <Field label="Địa chỉ" error={errors.address}>
            <Input value={values.address ?? ""} onChange={(event) => setField("address", event.target.value)} />
          </Field>
          <div className="md:col-span-2">
            <Field label="Ghi chú" error={errors.note}>
              <Textarea value={values.note ?? ""} onChange={(event) => setField("note", event.target.value)} />
            </Field>
          </div>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {INVENTORY_LABELS.close}
          </Button>
          <Button type="button" disabled={mutation.isPending} onClick={handleSubmit}>
            {mutation.isPending ? "Đang lưu" : INVENTORY_LABELS.save}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
