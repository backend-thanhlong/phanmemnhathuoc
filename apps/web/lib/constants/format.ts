export const VI_LOCALE = "vi-VN";
export const VND_CURRENCY = "VND";

export const DATE_FORMAT_OPTIONS: Intl.DateTimeFormatOptions = {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
};

export const DATE_TIME_FORMAT_OPTIONS: Intl.DateTimeFormatOptions = {
  ...DATE_FORMAT_OPTIONS,
  hour: "2-digit",
  minute: "2-digit",
};

export const VND_FORMAT_OPTIONS: Intl.NumberFormatOptions = {
  style: "currency",
  currency: VND_CURRENCY,
  maximumFractionDigits: 0,
};

