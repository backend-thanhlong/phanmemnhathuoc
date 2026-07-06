import { Tags } from "lucide-react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export default function ProductCategoriesPage() {
  return (
    <DashboardLayout contentClassName="space-y-5">
      <div>
        <h1 className="text-2xl font-semibold tracking-normal">Danh mục thuốc</h1>
        <p className="mt-1 max-w-3xl text-sm text-muted-foreground">Quản lý nhóm thuốc và phân loại hàng hóa.</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Danh mục thuốc</CardTitle>
          <CardDescription>Nhóm thuốc, phân loại hàng hóa và các thuộc tính danh mục.</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="rounded-md border bg-background p-6 text-center">
            <Tags className="mx-auto h-8 w-8 text-muted-foreground" />
            <div className="mt-3 text-sm font-semibold">Chưa có chức năng quản lý danh mục thuốc chi tiết.</div>
            <div className="mt-1 text-sm text-muted-foreground">
              Màn hình này đã được tạo để chuẩn bị cho luồng quản lý danh mục thuốc.
            </div>
          </div>
        </CardContent>
      </Card>
    </DashboardLayout>
  );
}
