"use client";

import { ArrowRight, CheckCircle2, Loader2, Save } from "lucide-react";
import { useState } from "react";

import { ProductCreateSetup } from "@/components/products/product-create-setup";
import { ProductForm, productToPayload } from "@/components/products/product-form";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useToast } from "@/components/ui/toast";
import {
  createProduct,
  createProductBarcode,
  createProductPrice,
  listProductUnits,
  type ProductDetail,
} from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRICE_TYPES, PRODUCT_PAGE_LABELS, PRODUCT_PERMISSIONS, productErrorMessage } from "@/lib/constants/products";
import type { ProductFormValues } from "@/lib/schemas/products";

type CreateStep = "info" | "setup";

export function ProductCreateDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated: () => void;
}) {
  const { toast } = useToast();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const [resetSignal, setResetSignal] = useState(0);
  const [step, setStep] = useState<CreateStep>("info");
  const [createdProduct, setCreatedProduct] = useState<ProductDetail | null>(null);
  const [setupWarning, setSetupWarning] = useState("");
  const canManagePrice = hasPermission(PRODUCT_PERMISSIONS.managePrice);
  const formId = "product-create-modal-form";

  function resetDialog() {
    setLoading(false);
    setError(null);
    setStep("info");
    setCreatedProduct(null);
    setSetupWarning("");
    setResetSignal((current) => current + 1);
  }

  function handleOpenChange(nextOpen: boolean) {
    if (!nextOpen) {
      resetDialog();
    }
    onOpenChange(nextOpen);
  }

  function finishSetup() {
    resetDialog();
    onOpenChange(false);
  }

  async function handleSubmit(values: ProductFormValues) {
    setLoading(true);
    setError(null);
    try {
      const product = await createProduct(productToPayload(values));
      let childWarning = "";
      try {
        const units = await listProductUnits(product.id);
        const baseUnit = units.find((unit) => unit.is_base) ?? units[0];
        if (values.initial_barcode?.trim()) {
          await createProductBarcode(product.id, {
            code: values.initial_barcode.trim(),
            product_unit_id: baseUnit?.id,
            is_default: true,
          });
        }
        if (canManagePrice && values.initial_price?.trim() && baseUnit?.id) {
          await createProductPrice(product.id, {
            product_unit_id: baseUnit.id,
            price_type: PRICE_TYPES.RETAIL,
            price: values.initial_price.trim(),
            currency: "VND",
            starts_at: new Date().toISOString(),
            reason: "Tạo sản phẩm",
          });
        }
      } catch (childError) {
        childWarning = productErrorMessage(childError);
      }

      onCreated();
      setCreatedProduct(product);
      setSetupWarning(childWarning);
      setStep("setup");
      toast({
        title: "Đã tạo sản phẩm",
        description: "Tiếp tục thiết lập đơn vị, mã vạch, giá bán và vị trí.",
        tone: childWarning ? "warning" : "success",
      });
    } catch (submitError) {
      setError(submitError);
      toast({ title: "Không tạo được sản phẩm", description: productErrorMessage(submitError), tone: "danger" });
    } finally {
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="max-h-[calc(100vh-2rem)] max-w-6xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{PRODUCT_PAGE_LABELS.addProduct}</DialogTitle>
          <DialogDescription>
            {step === "info"
              ? "Nhập thông tin chính để tạo sản phẩm, sau đó thiết lập đơn vị, mã vạch, giá bán và vị trí."
              : "Hoàn thiện các thiết lập phục vụ nhập hàng, bán hàng POS và quản lý kho."}
          </DialogDescription>
        </DialogHeader>

        <CreateStepper step={step} />

        {step === "info" ? (
          <ProductForm
            mode="create"
            loading={loading}
            error={error}
            showBackButton={false}
            showSubmitButton={false}
            showInitialCommercialFields={false}
            formId={formId}
            resetSignal={resetSignal}
            onSubmit={handleSubmit}
          />
        ) : createdProduct ? (
          <ProductCreateSetup product={createdProduct} warning={setupWarning} />
        ) : null}

        <DialogFooter className="sticky bottom-0 -mx-5 -mb-5 border-t bg-popover px-5 py-4">
          {step === "info" ? (
            <>
              <Button type="button" variant="outline" onClick={() => handleOpenChange(false)} disabled={loading}>
                Đóng
              </Button>
              <Button type="submit" form={formId} disabled={loading}>
                {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4" />}
                Lưu & tiếp tục thiết lập
              </Button>
            </>
          ) : (
            <>
              <Button type="button" variant="outline" onClick={finishSetup}>
                Thiết lập sau
              </Button>
              <Button type="button" onClick={finishSetup}>
                <CheckCircle2 className="h-4 w-4" />
                Hoàn tất
              </Button>
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function CreateStepper({ step }: { step: CreateStep }) {
  const setupActive = step === "setup";
  return (
    <div className="mb-5 grid gap-3 rounded-md border bg-muted/30 p-3 md:grid-cols-[1fr_auto_1fr]">
      <StepItem
        active
        done={setupActive}
        title="1. Thông tin sản phẩm"
        description="Mã hàng, loại sản phẩm, nhóm hàng, đơn vị cơ sở"
      />
      <div className="hidden items-center text-muted-foreground md:flex">
        <ArrowRight className="h-4 w-4" />
      </div>
      <StepItem
        active={setupActive}
        done={false}
        title="2. Thiết lập bán hàng"
        description="Đơn vị quy đổi, mã vạch, giá bán, vị trí"
      />
    </div>
  );
}

function StepItem({
  active,
  done,
  title,
  description,
}: {
  active: boolean;
  done: boolean;
  title: string;
  description: string;
}) {
  return (
    <div className={active ? "rounded-md bg-background p-3 shadow-sm" : "rounded-md p-3 text-muted-foreground"}>
      <div className="flex items-center gap-2 text-sm font-semibold">
        {done ? <CheckCircle2 className="h-4 w-4 text-success" /> : null}
        {title}
      </div>
      <div className="mt-1 text-xs text-muted-foreground">{description}</div>
    </div>
  );
}
