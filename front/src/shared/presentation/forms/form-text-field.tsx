'use client';

import { FieldError, Description, Input, Label, TextField } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { Controller, type Control, type FieldValues, type Path } from 'react-hook-form';

export interface FormTextFieldProps<T extends FieldValues, Out = T> {
  control: Control<T, unknown, Out>;
  name: Path<T>;
  label: string;
  type?: 'text' | 'email';
  autoComplete?: string;
  description?: string;
  /** Soft keyboard hint (e.g. `numeric`), with `pattern` for the digits keypad on phones. */
  inputMode?: 'numeric' | 'text' | 'email';
  pattern?: string;
  maxLength?: number;
  autoFocus?: boolean;
}

export const fieldId = (name: string) => `field-${name}`;

/** react-hook-form Controller + HeroUI TextField, with the zod message key translated. */
export function FormTextField<T extends FieldValues, Out = T>({
  control,
  name,
  label,
  type = 'text',
  autoComplete,
  description,
  inputMode,
  pattern,
  maxLength,
  autoFocus,
}: FormTextFieldProps<T, Out>) {
  const t = useTranslations();
  return (
    <Controller
      control={control}
      name={name}
      render={({ field, fieldState }) => (
        <TextField
          id={fieldId(name)}
          name={field.name}
          value={(field.value as string | undefined) ?? ''}
          onChange={field.onChange}
          onBlur={field.onBlur}
          isInvalid={Boolean(fieldState.error)}
          validationBehavior="aria"
          type={type}
          autoComplete={autoComplete}
          inputMode={inputMode}
          pattern={pattern}
          maxLength={maxLength}
          autoFocus={autoFocus}
          fullWidth
        >
          <Label>{label}</Label>
          <Input ref={field.ref} className="min-h-11" />
          {description ? <Description>{description}</Description> : null}
          <FieldError>
            {fieldState.error?.message ? t(fieldState.error.message as never) : null}
          </FieldError>
        </TextField>
      )}
    />
  );
}
