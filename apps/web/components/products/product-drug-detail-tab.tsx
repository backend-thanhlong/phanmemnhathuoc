import { BooleanBadge, EmptyState, FieldView } from "@/components/products/product-ui";
import type { ProductDetail } from "@/lib/api/products";
import { NON_DRUG_TYPE_LABELS, PRODUCT_FORM_LABELS, PRODUCT_TYPES } from "@/lib/constants/products";

export function ProductDrugDetailTab({ product }: { product: ProductDetail }) {
  if (product.product_type !== PRODUCT_TYPES.DRUG) {
    return (
      <div className="grid gap-3 md:grid-cols-2">
        <FieldView
          label={PRODUCT_FORM_LABELS.nonDrugType}
          value={
            product.non_drug_type
              ? NON_DRUG_TYPE_LABELS[product.non_drug_type as keyof typeof NON_DRUG_TYPE_LABELS] ?? product.non_drug_type
              : undefined
          }
        />
        <FieldView label={PRODUCT_FORM_LABELS.storageCondition} value={product.storage_condition} />
      </div>
    );
  }

  if (!product.drug_details) {
    return <EmptyState title="Chưa có thông tin thuốc" />;
  }

  const detail = product.drug_details;
  return (
    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
      <FieldView label={PRODUCT_FORM_LABELS.activeIngredient} value={detail.active_ingredient} />
      <FieldView label={PRODUCT_FORM_LABELS.strength} value={detail.strength} />
      <FieldView label={PRODUCT_FORM_LABELS.dosageForm} value={detail.dosage_form} />
      <FieldView label={PRODUCT_FORM_LABELS.routeOfAdministration} value={detail.route_of_administration} />
      <FieldView label={PRODUCT_FORM_LABELS.registrationNumber} value={detail.registration_number} />
      <FieldView label={PRODUCT_FORM_LABELS.drugGroupId} value={detail.drug_group_name || detail.drug_group_id} />
      <FieldView label={PRODUCT_FORM_LABELS.prescriptionRequired} value={<BooleanBadge value={detail.prescription_required} />} />
      <FieldView label={PRODUCT_FORM_LABELS.specialControlled} value={<BooleanBadge value={detail.special_controlled} />} />
      <FieldView label={PRODUCT_FORM_LABELS.storageCondition} value={detail.storage_condition} />
    </div>
  );
}
