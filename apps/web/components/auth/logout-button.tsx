"use client";

import { Loader2, LogOut } from "lucide-react";
import { useState } from "react";

import { Button, type ButtonProps } from "@/components/ui/button";
import { logout } from "@/lib/api/client";

type LogoutButtonProps = Omit<ButtonProps, "onClick" | "type"> & {
  showLabel?: boolean;
};

export function LogoutButton({
  "aria-label": ariaLabel,
  children,
  disabled,
  showLabel = false,
  size,
  variant = "ghost",
  ...props
}: LogoutButtonProps) {
  const [isLoggingOut, setIsLoggingOut] = useState(false);

  async function handleLogout() {
    if (isLoggingOut) {
      return;
    }

    setIsLoggingOut(true);
    try {
      await logout();
    } finally {
      window.location.replace("/login");
    }
  }

  return (
    <Button
      {...props}
      aria-label={ariaLabel ?? (showLabel ? undefined : "Đăng xuất")}
      disabled={disabled || isLoggingOut}
      size={size ?? (showLabel ? "default" : "icon")}
      type="button"
      variant={variant}
      onClick={handleLogout}
    >
      {isLoggingOut ? <Loader2 className="h-4 w-4 animate-spin" /> : <LogOut className="h-4 w-4" />}
      {showLabel ? children ?? "Đăng xuất" : null}
    </Button>
  );
}
