export type ThemeMode = "light" | "dark" | "oled" | "terminal";

export interface AppearanceSettings {
  theme: ThemeMode;
  accentColor: string;
  fontFamily: string;
  fontWeight: number;
}

export const STORAGE_KEY = "phoneinfogaz1_appearance_v1";

export const DEFAULT_APPEARANCE: AppearanceSettings = {
  theme: "dark",
  accentColor: "#38bdf8",
  fontFamily: "system",
  fontWeight: 400,
};

export const FONT_OPTIONS: Array<{
  id: string;
  label: string;
  stack: string;
}> = [
  {
    id: "system",
    label: "System Default",
    stack:
      '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif',
  },
  {
    id: "monospace",
    label: "Terminal Monospace",
    stack:
      'ui-monospace, "Roboto Mono", "Fira Code", SFMono-Regular, Menlo, Monaco, Consolas, monospace',
  },
  {
    id: "sans",
    label: "Clean Geometric Sans",
    stack: '"Trebuchet MS", Roboto, "Helvetica Neue", Arial, sans-serif',
  },
  {
    id: "serif",
    label: "Classic Serif",
    stack: 'Georgia, "Times New Roman", Times, serif',
  },
  {
    id: "condensed",
    label: "Condensed Tech",
    stack: '"Roboto Condensed", "Arial Narrow", Arial, sans-serif',
  },
];

export const WEIGHT_OPTIONS: Array<{ value: number; label: string }> = [
  { value: 300, label: "Light" },
  { value: 400, label: "Normal" },
  { value: 500, label: "Medium" },
  { value: 600, label: "Semi-Bold" },
  { value: 700, label: "Bold" },
  { value: 800, label: "Extra Bold" },
];

export const ACCENT_SWATCHES: Array<{ name: string; hex: string }> = [
  { name: "Sky Cyan", hex: "#38bdf8" },
  { name: "Terminal Green", hex: "#39ff14" },
  { name: "Emerald", hex: "#10b981" },
  { name: "Electric Purple", hex: "#a855f7" },
  { name: "Neon Pink", hex: "#ec4899" },
  { name: "Amber Gold", hex: "#f59e0b" },
  { name: "Crimson", hex: "#ef4444" },
  { name: "Royal Blue", hex: "#3b82f6" },
  { name: "Pure White", hex: "#f8fafc" },
];

function getFontStack(id: string): string {
  const found = FONT_OPTIONS.find((f) => f.id === id);
  return found ? found.stack : FONT_OPTIONS[0].stack;
}

function hexToRgb(hex: string): { r: number; g: number; b: number } {
  const clean = hex.replace("#", "").trim();
  if (clean.length === 3) {
    const r = parseInt(clean[0] + clean[0], 16);
    const g = parseInt(clean[1] + clean[1], 16);
    const b = parseInt(clean[2] + clean[2], 16);
    return { r, g, b };
  }
  if (clean.length === 6) {
    const r = parseInt(clean.slice(0, 2), 16);
    const g = parseInt(clean.slice(2, 4), 16);
    const b = parseInt(clean.slice(4, 6), 16);
    if (!Number.isNaN(r) && !Number.isNaN(g) && !Number.isNaN(b)) {
      return { r, g, b };
    }
  }
  return { r: 56, g: 189, b: 248 };
}

function getContrastText(hex: string): string {
  const { r, g, b } = hexToRgb(hex);
  const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255;
  return luminance > 0.62 ? "#0b0f19" : "#ffffff";
}

export function loadAppearance(): AppearanceSettings {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return { ...DEFAULT_APPEARANCE };
    }
    const parsed = JSON.parse(raw) as Partial<AppearanceSettings>;
    const theme: ThemeMode =
      parsed.theme === "light" ||
      parsed.theme === "dark" ||
      parsed.theme === "oled" ||
      parsed.theme === "terminal"
        ? parsed.theme
        : DEFAULT_APPEARANCE.theme;
    const accentColor =
      typeof parsed.accentColor === "string" &&
      /^#[0-9a-fA-F]{3,6}$/.test(parsed.accentColor)
        ? parsed.accentColor
        : DEFAULT_APPEARANCE.accentColor;
    const fontFamily =
      typeof parsed.fontFamily === "string"
        ? parsed.fontFamily
        : DEFAULT_APPEARANCE.fontFamily;
    const fontWeight =
      typeof parsed.fontWeight === "number" &&
      parsed.fontWeight >= 300 &&
      parsed.fontWeight <= 800
        ? parsed.fontWeight
        : DEFAULT_APPEARANCE.fontWeight;
    return { theme, accentColor, fontFamily, fontWeight };
  } catch {
    return { ...DEFAULT_APPEARANCE };
  }
}

export function saveAppearance(settings: AppearanceSettings): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
  } catch {
    // Ignore storage errors
  }
  applyAppearance(settings);
}

export function applyAppearance(settings: AppearanceSettings): void {
  const root = document.documentElement;
  root.setAttribute("data-theme", settings.theme);

  const { r, g, b } = hexToRgb(settings.accentColor);
  const contrast = getContrastText(settings.accentColor);

  // If user chose Terminal theme and left default system font, prefer monospace
  const effectiveFont =
    settings.theme === "terminal" && settings.fontFamily === "system"
      ? getFontStack("monospace")
      : getFontStack(settings.fontFamily);

  root.style.setProperty("--app-accent", settings.accentColor);
  root.style.setProperty("--app-accent-rgb", `${r}, ${g}, ${b}`);
  root.style.setProperty("--app-accent-contrast", contrast);
  root.style.setProperty("--app-font-family", effectiveFont);
  root.style.setProperty("--app-font-weight", String(settings.fontWeight));
  root.style.setProperty(
    "--app-heading-weight",
    String(Math.min(900, settings.fontWeight + 200))
  );

  // Notify native Android wrapper to sync toolbar, status bar, and navigation bar
  const bridge = (
    window as unknown as {
      AndroidThemeBridge?: {
        applyTheme?: (
          theme: string,
          bgHex: string,
          toolbarHex: string,
          accentHex: string,
          isDark: boolean
        ) => void;
      };
    }
  ).AndroidThemeBridge;

  if (bridge && typeof bridge.applyTheme === "function") {
    let bgHex = "#0f172a";
    let toolbarHex = "#0f172a";
    let isDark = true;
    if (settings.theme === "light") {
      bgHex = "#f8fafc";
      toolbarHex = "#1e293b";
      isDark = false;
    } else if (settings.theme === "oled") {
      bgHex = "#000000";
      toolbarHex = "#000000";
      isDark = true;
    } else if (settings.theme === "terminal") {
      bgHex = "#000000";
      toolbarHex = "#050a05";
      isDark = true;
    }
    bridge.applyTheme(
      settings.theme,
      bgHex,
      toolbarHex,
      settings.accentColor,
      isDark
    );
  }
}

export function applyStoredAppearance(): AppearanceSettings {
  const settings = loadAppearance();
  applyAppearance(settings);
  return settings;
}
