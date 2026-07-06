import { BadgeDollarSign } from "lucide-react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export default function ProductPricesPage() {
  return (
    <DashboardLayout contentClassName="space-y-5">
      <div>
        <h1 className="text-2xl font-semibold tracking-normal">Bảng giá</h1>
        <p className="mt-1 max-w-3xl text-sm text-muted-foreground">Theo dõi và quản lý giá bán theo sản phẩm.</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Bảng giá sản phẩm</CardTitle>
          <CardDescription>Giá bán lẻ, giá bán buôn và thời gian hiệu lực theo từng sản phẩm.</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="rounded-md border bg-background p-6 text-center">
            <BadgeDollarSign className="mx-auto h-8 w-8 text-muted-foreground" />
            <div className="mt-3 text-sm font-semibold">Giá bán hiện được quản lý trong chi tiết từng sản phẩm.</div>
            <div className="mt-1 text-sm text-muted-foreground">
              Vào Thuốc & Hàng hóa, chọn một sản phẩm, rồi mở tab Giá bán để cập nhật bảng giá.
            </div>
          </div>
        </CardContent>
      </Card>
    </DashboardLayout>
  );
}
