import { languageTags, messages } from "./i18n";
import type { Locale } from "./types";

export function formatMinutes(minutes: number | undefined, locale: Locale): string {
  if (!minutes) return "";
  if (minutes < 60) return `${minutes} ${messages[locale].min}`;
  const hours = Math.floor(minutes / 60);
  const remainder = minutes % 60;
  return remainder
    ? `${hours} ${messages[locale].hour} ${remainder} ${messages[locale].min}`
    : `${hours} ${messages[locale].hour}`;
}

export function formatDate(value: string, locale: Locale): string {
  return new Intl.DateTimeFormat(languageTags[locale], {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC"
  }).format(new Date(value));
}

export function formatNumber(value: number, locale: Locale): string {
  return new Intl.NumberFormat(languageTags[locale], { maximumFractionDigits: 1 }).format(value);
}

export function recipeInitial(title: string, locale: Locale): string {
  return Array.from(title.trim())[0]?.toLocaleUpperCase(languageTags[locale]) ?? "V";
}
