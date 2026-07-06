"use client";

import { Barcode, MapPin, PackageCheck, Ruler, Tags } from "lucide-react";

import { ProductBarcodesTab } from "@/components/products/product-barcodes-tab";
import { ProductLocationsTab } from "@/components/products/product-locations-tab";
import { ProductPricesTab } from "@/components/products/product-prices-tab";
import { ProductUnitsTab } from "@/components/products/product-units-tab";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { ProductDetail } from "@/lib/api/products";
import { PRODUCT_TYPE_LABELS } from "@/lib/constants/products";

export function ProductCreateSetup({
  product,
  warning,
}: {
  product: ProductDetail;
  warning?: string;
}) {
  return (
    <div className="space-y-4">
      <div className="rounded-md border bg-muted/35 p-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="space-y-1">
            <div className="flex items-center gap-2 text-sm font-medium text-muted-foreground">
              <PackageCheck className="h-4 w-4" />
              Sản phẩm đã được tạo
            </div>
            <div className="text-lg font-semibold">{product.name}</div>
            <div className="text-sm text-muted-foreground">{product.code}</div>
          </div>
          <div className="flex flex-wrap gap-2">
            <Badge>{PRODUCT_TYPE_LABELS[product.product_type]}</Badge>
            {product.base_unit_name ? <Badge tone="muted">Đơn vị cơ sở: {product.base_unit_name}</Badge> : null}
          </div>
        </div>
      </div>

      {warning ? (
        <Alert tone="warning">
          <AlertTitle>Cần kiểm tra dữ liệu thiết lập</AlertTitle>
          <AlertDescription>{warning}</AlertDescription>
        </Alert>
      ) : null}

      <Tabs defaultValue="units">
        <TabsList>
          <TabsTrigger value="units">
            <Ruler className="mr-2 h-4 w-4" />
            Đơn vị & Quy đổi
          </TabsTrigger>
          <TabsTrigger value="barcodes">
            <Barcode className="mr-2 h-4 w-4" />
            Mã vạch
          </TabsTrigger>
          <TabsTrigger value="prices">
            <Tags className="mr-2 h-4 w-4" />
            Giá bán
          </TabsTrigger>
          <TabsTrigger value="locations">
            <MapPin className="mr-2 h-4 w-4" />
            Vị trí
          </TabsTrigger>
        </TabsList>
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
      </Tabs>
    </div>
  );
}
