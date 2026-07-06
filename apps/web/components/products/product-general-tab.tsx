import { FieldView, ProductStatusBadge, ProductTypeBadge } from "@/components/products/product-ui";
import type { ProductDetail } from "@/lib/api/products";
import { NON_DRUG_TYPE_LABELS, PRODUCT_FORM_LABELS } from "@/lib/constants/products";

export function ProductGeneralTab({ product }: { product: ProductDetail }) {
  return (
    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
      <FieldView label={PRODUCT_FORM_LABELS.code} value={product.code} />
      <FieldView label={PRODUCT_FORM_LABELS.name} value={product.name} />
      <FieldView label={PRODUCT_FORM_LABELS.productType} value={<ProductTypeBadge type={product.product_type} />} />
      <FieldView label={PRODUCT_FORM_LABELS.status} value={<ProductStatusBadge status={product.status} />} />
      <FieldView label={PRODUCT_FORM_LABELS.categoryId} value={product.category_name || product.category_id} />
      <FieldView label={PRODUCT_FORM_LABELS.manufacturerId} value={product.manufacturer_name || product.manufacturer_id} />
      <FieldView label={PRODUCT_FORM_LABELS.countryOfOrigin} value={product.country_of_origin} />
      <FieldView label={PRODUCT_FORM_LABELS.packageSpec} value={product.package_spec} />
      <FieldView label={PRODUCT_FORM_LABELS.weight} value={product.weight} />
      {product.non_drug_type ? (
        <FieldView
          label={PRODUCT_FORM_LABELS.nonDrugType}
          value={NON_DRUG_TYPE_LABELS[product.non_drug_type as keyof typeof NON_DRUG_TYPE_LABELS] ?? product.non_drug_type}
        />
      ) : null}
      <FieldView label={PRODUCT_FORM_LABELS.storageCondition} value={product.storage_condition} />
      <FieldView label={PRODUCT_FORM_LABELS.note} value={product.note} />
    </div>
  );
}
