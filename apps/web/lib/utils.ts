import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

import { DATE_FORMAT_OPTIONS, DATE_TIME_FORMAT_OPTIONS, VI_LOCALE, VND_FORMAT_OPTIONS } from "@/lib/constants/format";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatVND(value: number) {
  return new Intl.NumberFormat(VI_LOCALE, VND_FORMAT_OPTIONS).format(value);
}

export function formatDateVN(value: Date | string | number) {
  return new Intl.DateTimeFormat(VI_LOCALE, DATE_FORMAT_OPTIONS).format(new Date(value));
}

export function formatDateTimeVN(value: Date | string | number) {
  return new Intl.DateTimeFormat(VI_LOCALE, DATE_TIME_FORMAT_OPTIONS).format(new Date(value));
}
