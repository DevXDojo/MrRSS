export const themeColors = ['blue', 'green', 'purple', 'orange', 'graphite'] as const;

export function normalizeThemeColor(value: string) {
  return themeColors.find((color) => color === value) ?? 'blue';
}
