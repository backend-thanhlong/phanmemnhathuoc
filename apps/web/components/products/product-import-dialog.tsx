"use client";

import { FileDown, Loader2, Upload } from "lucide-react";
import { useState } from "react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useToast } from "@/components/ui/toast";
import { downloadProductImportTemplate, importProducts, type ProductImportResult } from "@/lib/api/products";
import { PRODUCT_PAGE_LABELS, productErrorMessage } from "@/lib/constants/products";
import { saveBlob } from "@/components/products/product-ui";

export function ProductImportDialog({
  open,
  onOpenChange,
  onImported,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onImported: () => void;
}) {
  const { toast } = useToast();
  const [file, setFile] = useState<File | null>(null);
  const [upsert, setUpsert] = useState(false);
  const [loading, setLoading] = useState(false);
  const [templateLoading, setTemplateLoading] = useState(false);
  const [result, setResult] = useState<ProductImportResult | null>(null);

  async function handleTemplate() {
    setTemplateLoading(true);
    try {
      const response = await downloadProductImportTemplate();
      saveBlob(response.blob, response.fileName ?? "products-import-template.xlsx");
    } catch (error) {
      toast({ title: "Không tải được file mẫu", description: productErrorMessage(error), tone: "danger" });
    } finally {
      setTemplateLoading(false);
    }
  }

  async function handleImport() {
    if (!file) {
      toast({ title: "Chọn file Excel trước khi import", tone: "warning" });
      return;
    }
    setLoading(true);
    setResult(null);
    try {
      const response = await importProducts(file, { upsert, auto_create_refs: true });
      setResult(response.data);
      onImported();
      toast({
        title: response.data.failed_count > 0 ? "Import thành công một phần" : "Import thành công",
        description: `${response.data.success_count} dòng thành công, ${response.data.failed_count} dòng lỗi.`,
        tone: response.data.failed_count > 0 ? "warning" : "success",
      });
    } catch (error) {
      toast({ title: "Import thất bại", description: productErrorMessage(error), tone: "danger" });
    } finally {
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-4xl">
        <DialogHeader>
          <DialogTitle>{PRODUCT_PAGE_LABELS.importExcel}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          <div className="grid gap-3 md:grid-cols-[1fr_auto]">
            <input
              type="file"
              accept=".xlsx"
              className="block w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              onChange={(event) => setFile(event.target.files?.[0] ?? null)}
            />
            <Button type="button" variant="outline" onClick={handleTemplate} disabled={templateLoading}>
              {templateLoading ? <Loader2 className="h-4 w-4 animate-spin" /> : <FileDown className="h-4 w-4" />}
              {PRODUCT_PAGE_LABELS.importTemplate}
            </Button>
          </div>
          <label className="flex items-center gap-3 text-sm">
            <Switch checked={upsert} onCheckedChange={setUpsert} />
            Cập nhật sản phẩm nếu mã hàng đã tồn tại
          </label>
          {result ? (
            <Alert tone={result.failed_count > 0 ? "warning" : "success"}>
              <AlertTitle>{result.failed_count > 0 ? PRODUCT_PAGE_LABELS.importPartial : "Import hoàn tất"}</AlertTitle>
              <AlertDescription>
                Thành công: {result.success_count}, lỗi: {result.failed_count}, tạo mới: {result.created_count}, cập nhật:{" "}
                {result.updated_count}.
              </AlertDescription>
            </Alert>
          ) : null}
          {result?.errors.length ? (
            <div className="max-h-80 overflow-auto rounded-md border">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Sheet</TableHead>
                    <TableHead>Dòng</TableHead>
                    <TableHead>Trường</TableHead>
                    <TableHead>Mã lỗi</TableHead>
                    <TableHead>Nội dung</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {result.errors.map((item, index) => (
                    <TableRow key={`${item.sheet}-${item.row}-${item.field}-${index}`}>
                      <TableCell>{item.sheet}</TableCell>
                      <TableCell>{item.row}</TableCell>
                      <TableCell>{item.field}</TableCell>
                      <TableCell className="font-mono text-xs">{item.code}</TableCell>
                      <TableCell>{item.message}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          ) : null}
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={loading}>
            Đóng
          </Button>
          <Button type="button" onClick={handleImport} disabled={loading}>
            {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <Upload className="h-4 w-4" />}
            Import
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
