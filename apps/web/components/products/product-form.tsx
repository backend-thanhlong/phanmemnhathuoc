"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Loader2, Plus, Save } from "lucide-react";
import Link from "next/link";
import type React from "react";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FormField, FormGrid, FormLabel, FormMessage, FormSection, FormSectionTitle, RequiredMark } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import {
  createProductCategory,
  listProductCategories,
  type ProductDetail,
  type UpsertProductPayload,
} from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import {
  NON_DRUG_TYPE_LABELS,
  NON_DRUG_TYPES,
  PRODUCT_FORM_LABELS,
  PRODUCT_PAGE_LABELS,
  PRODUCT_PERMISSIONS,
  PRODUCT_STATUS,
  PRODUCT_STATUS_LABELS,
  PRODUCT_TYPE_LABELS,
  PRODUCT_TYPES,
  productErrorMessage,
} from "@/lib/constants/products";
import { productCreateSchema, type ProductFormValues } from "@/lib/schemas/products";
import { useToast } from "@/components/ui/toast";

const emptyDrugDetails = {
  active_ingredient: "",
  strength: "",
  dosage_form: "",
  route_of_administration: "",
  registration_number: "",
  drug_group_id: "",
  prescription_required: false,
  storage_condition: "",
  special_controlled: false,
};

export function ProductForm({
  mode,
  initialProduct,
  loading,
  error,
  showBackButton = true,
  showSubmitButton = true,
  showInitialCommercialFields = true,
  formId,
  resetSignal,
  onSubmit,
}: {
  mode: "create" | "edit";
  initialProduct?: ProductDetail;
  loading: boolean;
  error?: unknown;
  showBackButton?: boolean;
  showSubmitButton?: boolean;
  showInitialCommercialFields?: boolean;
  formId?: string;
  resetSignal?: number;
  onSubmit: (values: ProductFormValues) => Promise<void>;
}) {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const canManagePrice = hasPermission(PRODUCT_PERMISSIONS.managePrice);
  const [categoryDialogOpen, setCategoryDialogOpen] = useState(false);
  const [newCategory, setNewCategory] = useState({ code: "", name: "" });
  const categories = useQuery({
    queryKey: ["product-category-options"],
    queryFn: () => listProductCategories({ limit: 100 }),
  });
  const form = useForm<ProductFormValues>({
    resolver: zodResolver(productCreateSchema),
    defaultValues: productToFormValues(initialProduct),
  });
  const productType = form.watch("product_type");
  const createCategoryMutation = useMutation({
    mutationFn: () => createProductCategory(newCategory),
    onSuccess: async (category) => {
      await queryClient.invalidateQueries({ queryKey: ["product-category-options"] });
      form.setValue("category_id", category.id, { shouldDirty: true, shouldValidate: true });
      setNewCategory({ code: "", name: "" });
      setCategoryDialogOpen(false);
      toast({ title: "Đã thêm nhóm hàng", tone: "success" });
    },
    onError: (mutationError) => {
      toast({ title: "Không thêm được nhóm hàng", description: productErrorMessage(mutationError), tone: "danger" });
    },
  });

  useEffect(() => {
    form.reset(productToFormValues(initialProduct));
  }, [form, initialProduct, resetSignal]);

  useEffect(() => {
    if (productType === PRODUCT_TYPES.DRUG && !form.getValues("drug_details")) {
      form.setValue("drug_details", emptyDrugDetails);
    }
  }, [form, productType]);

  async function handleSubmit(values: ProductFormValues) {
    await onSubmit(values);
  }

  return (
    <form id={formId} className="space-y-5" onSubmit={form.handleSubmit(handleSubmit)}>
      {showBackButton || showSubmitButton ? (
      <div className="flex flex-wrap items-center justify-between gap-3">
        {showBackButton ? (
        <Button type="button" variant="outline" asChild>
          <Link href={initialProduct ? `/products/${initialProduct.id}` : "/products"}>
            <ArrowLeft className="h-4 w-4" />
            Quay lại
          </Link>
        </Button>
        ) : (
          <div />
        )}
        {showSubmitButton ? (
          <Button type="submit" disabled={loading}>
            {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4" />}
            {mode === "create" ? PRODUCT_PAGE_LABELS.create : PRODUCT_PAGE_LABELS.update}
          </Button>
        ) : null}
      </div>
      ) : null}

      {initialProduct?.status === PRODUCT_STATUS.STOPPED ? (
        <Alert tone="warning">
          <AlertTitle>Sản phẩm đã ngừng kinh doanh</AlertTitle>
          <AlertDescription>Backend sẽ quyết định những trường còn được phép cập nhật.</AlertDescription>
        </Alert>
      ) : null}
      {error ? (
        <Alert tone="danger">
          <AlertTitle>Không lưu được sản phẩm</AlertTitle>
          <AlertDescription>{productErrorMessage(error)}</AlertDescription>
        </Alert>
      ) : null}

      <FormSection>
        <FormSectionTitle>{PRODUCT_FORM_LABELS.general}</FormSectionTitle>
        <FormGrid>
          <TextInput label={PRODUCT_FORM_LABELS.code} required error={form.formState.errors.code?.message} {...form.register("code")} />
          <TextInput label={PRODUCT_FORM_LABELS.name} required error={form.formState.errors.name?.message} {...form.register("name")} />
          <FormField>
            <FormLabel>
              {PRODUCT_FORM_LABELS.productType}
              <RequiredMark />
            </FormLabel>
            <Select {...form.register("product_type")} disabled={mode === "edit"}>
              <option value={PRODUCT_TYPES.DRUG}>{PRODUCT_TYPE_LABELS.drug}</option>
              <option value={PRODUCT_TYPES.NON_DRUG}>{PRODUCT_TYPE_LABELS.non_drug}</option>
            </Select>
            <FormMessage>{form.formState.errors.product_type?.message}</FormMessage>
          </FormField>
          <FormField>
            <FormLabel>{PRODUCT_FORM_LABELS.status}</FormLabel>
            <Select {...form.register("status")}>
              <option value={PRODUCT_STATUS.ACTIVE}>{PRODUCT_STATUS_LABELS.active}</option>
              <option value={PRODUCT_STATUS.STOPPED}>{PRODUCT_STATUS_LABELS.stopped}</option>
            </Select>
          </FormField>
          <FormField>
            <FormLabel>{PRODUCT_FORM_LABELS.categoryId}</FormLabel>
            <div className="flex items-center gap-2">
              <Select className="min-w-0 flex-1" {...form.register("category_id")} disabled={categories.isLoading}>
                <option value=""></option>
                {categories.data?.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name} ({item.code})
                  </option>
                ))}
              </Select>
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="shrink-0"
                aria-label="Thêm nhóm hàng"
                onClick={() => setCategoryDialogOpen(true)}
              >
                <Plus className="h-4 w-4" />
              </Button>
            </div>
            <FormMessage>{form.formState.errors.category_id?.message}</FormMessage>
          </FormField>
          <FormField>
            <FormLabel>{PRODUCT_FORM_LABELS.manufacturerId}</FormLabel>
            <Input placeholder="Nhập tên nhà sản xuất" {...form.register("manufacturer_name")} />
            <FormMessage>{form.formState.errors.manufacturer_name?.message}</FormMessage>
          </FormField>
          <TextInput label={PRODUCT_FORM_LABELS.packageSpec} {...form.register("package_spec")} />
          <TextInput label={PRODUCT_FORM_LABELS.countryOfOrigin} {...form.register("country_of_origin")} />
          <TextInput label={PRODUCT_FORM_LABELS.weight} error={form.formState.errors.weight?.message} {...form.register("weight")} />
          <TextInput label={PRODUCT_FORM_LABELS.storageCondition} {...form.register("storage_condition")} />
        </FormGrid>
        <FormField>
          <FormLabel>{PRODUCT_FORM_LABELS.note}</FormLabel>
          <Textarea {...form.register("note")} />
        </FormField>
      </FormSection>

      {productType === PRODUCT_TYPES.DRUG ? (
        <FormSection>
          <FormSectionTitle>{PRODUCT_FORM_LABELS.drug}</FormSectionTitle>
          <FormGrid>
            <TextInput
              label={PRODUCT_FORM_LABELS.activeIngredient}
              required
              error={form.formState.errors.drug_details?.active_ingredient?.message}
              {...form.register("drug_details.active_ingredient")}
            />
            <TextInput label={PRODUCT_FORM_LABELS.strength} {...form.register("drug_details.strength")} />
            <TextInput label={PRODUCT_FORM_LABELS.dosageForm} {...form.register("drug_details.dosage_form")} />
            <TextInput label={PRODUCT_FORM_LABELS.routeOfAdministration} {...form.register("drug_details.route_of_administration")} />
            <TextInput label={PRODUCT_FORM_LABELS.registrationNumber} {...form.register("drug_details.registration_number")} />
            <TextInput
              label={PRODUCT_FORM_LABELS.drugGroupId}
              placeholder="Để trống nếu chưa có danh mục chọn"
              error={form.formState.errors.drug_details?.drug_group_id?.message}
              {...form.register("drug_details.drug_group_id")}
            />
            <SwitchField
              label={PRODUCT_FORM_LABELS.prescriptionRequired}
              checked={Boolean(form.watch("drug_details.prescription_required"))}
              onCheckedChange={(checked) => form.setValue("drug_details.prescription_required", checked)}
            />
            <SwitchField
              label={PRODUCT_FORM_LABELS.specialControlled}
              checked={Boolean(form.watch("drug_details.special_controlled"))}
              onCheckedChange={(checked) => form.setValue("drug_details.special_controlled", checked)}
            />
          </FormGrid>
          <FormField>
            <FormLabel>{PRODUCT_FORM_LABELS.storageCondition}</FormLabel>
            <Textarea {...form.register("drug_details.storage_condition")} />
          </FormField>
        </FormSection>
      ) : (
        <FormSection>
          <FormSectionTitle>{PRODUCT_FORM_LABELS.nonDrug}</FormSectionTitle>
          <FormField>
            <FormLabel>
              {PRODUCT_FORM_LABELS.nonDrugType}
              <RequiredMark />
            </FormLabel>
            <Select {...form.register("non_drug_type")}>
              <option value="">Chọn loại hàng hóa</option>
              {Object.values(NON_DRUG_TYPES).map((type) => (
                <option key={type} value={type}>
                  {NON_DRUG_TYPE_LABELS[type]}
                </option>
              ))}
            </Select>
            <FormMessage>{form.formState.errors.non_drug_type?.message}</FormMessage>
          </FormField>
        </FormSection>
      )}

      <FormSection>
        <FormSectionTitle>{PRODUCT_FORM_LABELS.initialUnit}</FormSectionTitle>
        <FormGrid>
          <TextInput label={PRODUCT_FORM_LABELS.baseUnitName} required error={form.formState.errors.base_unit_name?.message} {...form.register("base_unit_name")} />
          {mode === "create" && showInitialCommercialFields ? <TextInput label={PRODUCT_FORM_LABELS.barcode} {...form.register("initial_barcode")} /> : null}
          {mode === "create" && showInitialCommercialFields && canManagePrice ? (
            <TextInput label={PRODUCT_FORM_LABELS.salePrice} error={form.formState.errors.initial_price?.message} {...form.register("initial_price")} />
          ) : null}
        </FormGrid>
      </FormSection>
      <Dialog open={categoryDialogOpen} onOpenChange={setCategoryDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Thêm mới nhóm hàng</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <FormField>
              <FormLabel>
                Tên nhóm hàng
                <RequiredMark />
              </FormLabel>
              <Input
                value={newCategory.name}
                onChange={(event) => setNewCategory((current) => ({ ...current, name: event.target.value }))}
              />
            </FormField>
            <FormField>
              <FormLabel>Mã nhóm hàng</FormLabel>
              <Input
                value={newCategory.code}
                placeholder="Để trống để hệ thống tự sinh"
                onChange={(event) => setNewCategory((current) => ({ ...current, code: event.target.value }))}
              />
            </FormField>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setCategoryDialogOpen(false)} disabled={createCategoryMutation.isPending}>
              Đóng
            </Button>
            <Button
              type="button"
              disabled={createCategoryMutation.isPending || !newCategory.name.trim()}
              onClick={() => createCategoryMutation.mutate()}
            >
              {createCategoryMutation.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
              Thêm nhóm hàng
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </form>
  );
}

export function productToPayload(values: ProductFormValues): UpsertProductPayload {
  const payload: UpsertProductPayload = {
    code: values.code.trim(),
    name: values.name.trim(),
    product_type: values.product_type,
    category_id: emptyToUndefined(values.category_id),
    manufacturer_name: emptyToUndefined(values.manufacturer_name),
    package_spec: emptyToUndefined(values.package_spec),
    country_of_origin: emptyToUndefined(values.country_of_origin),
    weight: emptyToUndefined(values.weight),
    note: emptyToUndefined(values.note),
    storage_condition: emptyToUndefined(values.storage_condition),
    base_unit_name: values.base_unit_name.trim(),
  };
  if (values.product_type === PRODUCT_TYPES.DRUG && values.drug_details) {
    payload.drug_details = {
      active_ingredient: values.drug_details.active_ingredient.trim(),
      strength: emptyToUndefined(values.drug_details.strength),
      dosage_form: emptyToUndefined(values.drug_details.dosage_form),
      route_of_administration: emptyToUndefined(values.drug_details.route_of_administration),
      registration_number: emptyToUndefined(values.drug_details.registration_number),
      drug_group_id: emptyToUndefined(values.drug_details.drug_group_id),
      prescription_required: values.drug_details.prescription_required,
      storage_condition: emptyToUndefined(values.drug_details.storage_condition),
      special_controlled: values.drug_details.special_controlled,
    };
  }
  if (values.product_type === PRODUCT_TYPES.NON_DRUG) {
    payload.non_drug_type = emptyToUndefined(values.non_drug_type);
  }
  return payload;
}

function productToFormValues(product?: ProductDetail): ProductFormValues {
  return {
    code: product?.code ?? "",
    name: product?.name ?? "",
    product_type: product?.product_type ?? PRODUCT_TYPES.DRUG,
    category_id: product?.category_id ?? "",
    manufacturer_id: product?.manufacturer_id ?? "",
    manufacturer_name: product?.manufacturer_name ?? "",
    package_spec: product?.package_spec ?? "",
    country_of_origin: product?.country_of_origin ?? "",
    weight: product?.weight ?? "",
    note: product?.note ?? "",
    status: product?.status === PRODUCT_STATUS.STOPPED ? PRODUCT_STATUS.STOPPED : PRODUCT_STATUS.ACTIVE,
    non_drug_type: product?.non_drug_type ?? "",
    storage_condition: product?.storage_condition ?? "",
    base_unit_name: product?.base_unit_name ?? "",
    drug_details: product?.drug_details
      ? {
          active_ingredient: product.drug_details.active_ingredient ?? "",
          strength: product.drug_details.strength ?? "",
          dosage_form: product.drug_details.dosage_form ?? "",
          route_of_administration: product.drug_details.route_of_administration ?? "",
          registration_number: product.drug_details.registration_number ?? "",
          drug_group_id: product.drug_details.drug_group_id ?? "",
          prescription_required: product.drug_details.prescription_required,
          storage_condition: product.drug_details.storage_condition ?? "",
          special_controlled: product.drug_details.special_controlled,
        }
      : emptyDrugDetails,
    initial_barcode: "",
    initial_price: "",
  };
}

function TextInput({
  label,
  required,
  error,
  ...props
}: React.InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  required?: boolean;
  error?: string;
}) {
  return (
    <FormField>
      <FormLabel>
        {label}
        {required ? <RequiredMark /> : null}
      </FormLabel>
      <Input {...props} />
      <FormMessage>{error}</FormMessage>
    </FormField>
  );
}

function SwitchField({
  label,
  checked,
  onCheckedChange,
}: {
  label: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
}) {
  return (
    <FormField className="flex min-h-10 items-center justify-between rounded-md border px-3 py-2">
      <FormLabel>{label}</FormLabel>
      <Switch checked={checked} onCheckedChange={onCheckedChange} />
    </FormField>
  );
}

function emptyToUndefined(value?: string) {
  const trimmed = value?.trim();
  return trimmed ? trimmed : undefined;
}
