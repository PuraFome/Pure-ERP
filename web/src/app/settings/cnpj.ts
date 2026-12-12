const baseWeights = [5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2] as const;

export function normalizeCnpj(value: string): string {
  return value.trim().toUpperCase();
}

export function isValidCnpj(value: string): boolean {
  const cnpj = normalizeCnpj(value);
  if (!/^[A-Z0-9]{12}[0-9]{2}$/.test(cnpj) || /^([A-Z0-9])\1{11}[0-9]{2}$/.test(cnpj)) return false;
  const firstDigit = checkDigit(cnpj.slice(0, 12), baseWeights);
  const secondWeights = [6, ...baseWeights] as const;
  const secondDigit = checkDigit(`${cnpj.slice(0, 12)}${firstDigit}`, secondWeights);
  return cnpj.endsWith(`${firstDigit}${secondDigit}`);
}

function checkDigit(value: string, weights: readonly number[]): string {
  let sum = 0;
  for (let index = 0; index < value.length; index += 1) {
    sum += (value.charCodeAt(index) - 48) * weights[index];
  }
  const remainder = sum % 11;
  return String(remainder < 2 ? 0 : 11 - remainder);
}
