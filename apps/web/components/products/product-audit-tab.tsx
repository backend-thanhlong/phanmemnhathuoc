"use client";

import { useQuery } from "@tanstack/react-query";

import { EmptyState, ErrorState, LoadingRows } from "@/components/products/product-ui";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { listProductAuditLogs } from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRODUCT_PERMISSIONS, PRODUCT_QUERY_KEYS } from "@/lib/constants/products";
import { formatDateTimeVN } from "@/lib/utils";

export function ProductAuditTab({ productId }: { productId: string }) {
  const canReadAudit = hasPermission(PRODUCT_PERMISSIONS.auditRead);
  const logs = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.audit(productId),
    queryFn: () => listProductAuditLogs(productId),
    enabled: canReadAudit,
  });

  if (!canReadAudit) {
    return <EmptyState title="Bạn không có quyền xem lịch sử thay đổi" />;
  }
  if (logs.isError) {
    return <ErrorState error={logs.error} onRetry={() => void logs.refetch()} />;
  }

  return (
    <div className="overflow-x-auto rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Thời gian</TableHead>
            <TableHead>Người thực hiện</TableHead>
            <TableHead>Hành động</TableHead>
            <TableHead>Nguồn</TableHead>
            <TableHead>Nội dung thay đổi</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {logs.isLoading ? <LoadingRows columns={5} /> : null}
          {!logs.isLoading && logs.data?.length === 0 ? (
            <TableRow>
              <TableCell colSpan={5}>
                <EmptyState title="Chưa có lịch sử thay đổi" description="Endpoint audit hiện trả dữ liệu generic nếu backend chưa lọc theo sản phẩm." />
              </TableCell>
            </TableRow>
          ) : null}
          {logs.data?.map((log, index) => (
            <TableRow key={`${log.action}-${log.created_at}-${index}`}>
              <TableCell>{log.created_at ? formatDateTimeVN(log.created_at) : "-"}</TableCell>
              <TableCell>{log.user_id || "-"}</TableCell>
              <TableCell className="font-mono text-xs">{log.action}</TableCell>
              <TableCell>{sourceFromLog(log.action, log.after_data)}</TableCell>
              <TableCell>
                <details>
                  <summary className="cursor-pointer text-sm font-medium">Xem JSON</summary>
                  <pre className="mt-2 max-w-xl overflow-auto rounded-md bg-muted p-2 text-xs">
                    {JSON.stringify({ old_values: log.before_data, new_values: log.after_data, metadata: log.metadata }, null, 2)}
                  </pre>
                </details>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}

function sourceFromLog(action: string, data: unknown) {
  if (action.includes("import")) {
    return "Import";
  }
  if (typeof data === "object" && data && "source" in data && (data as { source?: string }).source === "import") {
    return "Import";
  }
  return "Thủ công";
}
