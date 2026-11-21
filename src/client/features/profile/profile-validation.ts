export interface EditableProfile {
  displayName: string;
  occupation: string;
}

export function validateEditableProfile(input: EditableProfile): Record<string, string> {
  const errors: Record<string, string> = {};
  const nameLength = [...input.displayName.trim()].length;
  if (nameLength < 1 || nameLength > 80) errors.displayName = "Enter a display name of 1 to 80 characters.";
  if ([...input.occupation.trim()].length > 100) errors.occupation = "Occupation must be at most 100 characters.";
  return errors;
}

export function formatAccuracy(value: number | null | undefined): string {
  return value == null ? "Not assessed" : `${Math.round(value * 100)}%`;
}
