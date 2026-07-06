"use client";

import { ProductAuditTab } from "@/components/products/product-audit-tab";
import { ProductBarcodesTab } from "@/components/products/product-barcodes-tab";
import { ProductDrugDetailTab } from "@/components/products/product-drug-detail-tab";
import { ProductGeneralTab } from "@/components/products/product-general-tab";
import { ProductLocationsTab } from "@/components/products/product-locations-tab";
import { ProductPricesTab } from "@/components/products/product-prices-tab";
import { ProductUnitsTab } from "@/components/products/product-units-tab";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { ProductDetail } from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRODUCT_PERMISSIONS, PRODUCT_TAB_LABELS } from "@/lib/constants/products";

export function ProductDetailTabs({ product }: { product: ProductDetail }) {
  const canReadAudit = hasPermission(PRODUCT_PERMISSIONS.auditRead);
  return (
    <Tabs defaultValue="general">
      <TabsList>
        <TabsTrigger value="general">{PRODUCT_TAB_LABELS.general}</TabsTrigger>
        <TabsTrigger value="drug">{PRODUCT_TAB_LABELS.drug}</TabsTrigger>
        <TabsTrigger value="units">{PRODUCT_TAB_LABELS.units}</TabsTrigger>
        <TabsTrigger value="barcodes">{PRODUCT_TAB_LABELS.barcodes}</TabsTrigger>
        <TabsTrigger value="prices">{PRODUCT_TAB_LABELS.prices}</TabsTrigger>
        <TabsTrigger value="locations">{PRODUCT_TAB_LABELS.locations}</TabsTrigger>
        {canReadAudit ? <TabsTrigger value="audit">{PRODUCT_TAB_LABELS.audit}</TabsTrigger> : null}
      </TabsList>
      <TabsContent value="general">
        <ProductGeneralTab product={product} />
      </TabsContent>
      <TabsContent value="drug">
        <ProductDrugDetailTab product={product} />
      </TabsContent>
      <TabsContent value="units">
        <ProductUnitsTab productId={product.id} />
      </TabsContent>
      <TabsContent value="barcodes">
        <ProductBarcodesTab productId={product.id} />
      </TabsContent>
      <TabsContent value="prices">
        <ProductPricesTab productId={product.id} />
      </TabsContent>
      <TabsContent value="locations">
        <ProductLocationsTab productId={product.id} />
      </TabsContent>
      {canReadAudit ? (
        <TabsContent value="audit">
          <ProductAuditTab productId={product.id} />
        </TabsContent>
      ) : null}
    </Tabs>
  );
}
