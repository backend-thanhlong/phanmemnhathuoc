"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Lock, Pill, UserRound } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { login } from "@/lib/api/client";

const schema = z.object({
  identifier: z.string().min(3, "Nhập email hoặc số điện thoại"),
  password: z.string().min(8, "Mật khẩu tối thiểu 8 ký tự"),
});

type FormValues = z.infer<typeof schema>;

export default function LoginPage() {
  const router = useRouter();
  const [error, setError] = useState("");
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { identifier: "", password: "" },
  });

  async function onSubmit(values: FormValues) {
    setError("");
    try {
      const payload = await login(values.identifier, values.password);
      if (payload.tenant.code === "SYSTEM" && payload.roles.includes("SUPER_ADMIN")) {
        router.replace("/system");
        return;
      }
      router.replace("/dashboard");
    } catch {
      setError("Thông tin đăng nhập không đúng hoặc tài khoản đã bị khóa.");
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-10">
      <Card className="w-full max-w-md">
        <CardHeader className="items-center text-center">
          <div className="flex h-12 w-12 items-center justify-center rounded-md bg-teal-700 text-white">
            <Pill className="h-6 w-6" />
          </div>
          <CardTitle className="mt-3 text-xl">Nhà thuốc An Tâm</CardTitle>
          <p className="text-sm text-slate-500">Đăng nhập hệ thống quản lý nhà thuốc</p>
        </CardHeader>
        <CardContent>
          <form className="space-y-4" onSubmit={handleSubmit(onSubmit)}>
            <div>
              <label className="mb-1.5 block text-sm font-medium">Email hoặc số điện thoại</label>
              <div className="relative">
                <UserRound className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
                <Input className="pl-9" autoComplete="username" {...register("identifier")} />
              </div>
              {errors.identifier ? <p className="mt-1 text-xs text-rose-600">{errors.identifier.message}</p> : null}
            </div>

            <div>
              <label className="mb-1.5 block text-sm font-medium">Mật khẩu</label>
              <div className="relative">
                <Lock className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
                <Input className="pl-9" type="password" autoComplete="current-password" {...register("password")} />
              </div>
              {errors.password ? <p className="mt-1 text-xs text-rose-600">{errors.password.message}</p> : null}
            </div>

            {error ? <div className="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700">{error}</div> : null}

            <Button className="w-full" type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Đang đăng nhập" : "Đăng nhập"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </main>
  );
}
