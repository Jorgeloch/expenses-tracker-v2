'use client';

import { Button, Description, FieldError, InputGroup, Label, TextField } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { Controller, type Control, type FieldValues, type Path } from 'react-hook-form';
import { EyeIcon, EyeOffIcon } from '@/shared/presentation/components/icons';
import { fieldId } from '@/shared/presentation/forms/form-text-field';

export interface PasswordFieldProps<T extends FieldValues> {
  control: Control<T>;
  name: Path<T>;
  label: string;
  autoComplete: 'current-password' | 'new-password';
  description?: string;
}

export function PasswordField<T extends FieldValues>({
  control,
  name,
  label,
  autoComplete,
  description,
}: PasswordFieldProps<T>) {
  const t = useTranslations();
  const [visible, setVisible] = useState(false);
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
          type={visible ? 'text' : 'password'}
          autoComplete={autoComplete}
          fullWidth
        >
          <Label>{label}</Label>
          <InputGroup fullWidth>
            <InputGroup.Input ref={field.ref} className="min-h-11" />
            <InputGroup.Suffix>
              <Button
                isIconOnly
                variant="ghost"
                aria-label={t('auth.showPassword')}
                aria-pressed={visible}
                onPress={() => setVisible((v) => !v)}
                className="min-h-11 min-w-11"
              >
                {visible ? <EyeOffIcon /> : <EyeIcon />}
              </Button>
            </InputGroup.Suffix>
          </InputGroup>
          {description ? <Description>{description}</Description> : null}
          <FieldError>
            {fieldState.error?.message ? t(fieldState.error.message as never) : null}
          </FieldError>
        </TextField>
      )}
    />
  );
}
