"use client";

import * as React from "react";
import { createPortal } from "react-dom";

import { cn } from "@/lib/utils";

type DropdownContextValue = {
  open: boolean;
  setOpen: (open: boolean) => void;
  triggerRef: React.RefObject<HTMLButtonElement | null>;
};

const DropdownContext = React.createContext<DropdownContextValue | null>(null);

function useDropdown() {
  const context = React.useContext(DropdownContext);
  if (!context) {
    throw new Error("DropdownMenu components must be used inside DropdownMenu");
  }
  return context;
}

export function DropdownMenu({ children }: { children: React.ReactNode }) {
  const [open, setOpen] = React.useState(false);
  const triggerRef = React.useRef<HTMLButtonElement>(null);
  return <DropdownContext.Provider value={{ open, setOpen, triggerRef }}>{children}</DropdownContext.Provider>;
}

export function DropdownMenuTrigger({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  const { setOpen, triggerRef } = useDropdown();
  return (
    <button
      ref={triggerRef}
      type="button"
      className={cn(
        "inline-flex h-9 items-center justify-center rounded-md px-2 text-sm transition-colors hover:bg-muted",
        className,
      )}
      onClick={() => setOpen(true)}
    >
      {children}
    </button>
  );
}

export function DropdownMenuContent({ className, children }: { className?: string; children: React.ReactNode }) {
  const { open, setOpen, triggerRef } = useDropdown();
  const [mounted, setMounted] = React.useState(false);
  const [position, setPosition] = React.useState({ top: 0, left: 0 });

  React.useEffect(() => setMounted(true), []);
  React.useEffect(() => {
    if (!open) {
      return;
    }
    const rect = triggerRef.current?.getBoundingClientRect();
    if (rect) {
      setPosition({ top: rect.bottom + 6, left: Math.max(8, rect.right - 192) });
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
      }
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [open, setOpen, triggerRef]);

  if (!mounted || !open) {
    return null;
  }

  return createPortal(
    <>
      <button aria-label="Đóng menu" className="fixed inset-0 z-40 cursor-default" onClick={() => setOpen(false)} />
      <div
        className={cn(
          "fixed z-50 min-w-48 rounded-md border bg-popover p-1 text-popover-foreground shadow-clinical",
          className,
        )}
        style={{ top: position.top, left: position.left }}
      >
        {children}
      </div>
    </>,
    document.body,
  );
}

export function DropdownMenuItem({
  className,
  children,
  onSelect,
  disabled,
}: {
  className?: string;
  children: React.ReactNode;
  onSelect?: () => void;
  disabled?: boolean;
}) {
  const { setOpen } = useDropdown();
  return (
    <button
      type="button"
      disabled={disabled}
      className={cn(
        "flex h-9 w-full items-center gap-2 rounded-sm px-2 text-left text-sm transition-colors hover:bg-muted disabled:cursor-not-allowed disabled:opacity-50",
        className,
      )}
      onClick={() => {
        onSelect?.();
        setOpen(false);
      }}
    >
      {children}
    </button>
  );
}
