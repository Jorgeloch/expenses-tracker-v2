'use client';

import { FieldError, Label, ListBox, Select } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { Controller, type Control } from 'react-hook-form';
import { fieldId } from '@/shared/presentation/forms/form-text-field';
import type { Bank } from '../../domain/entities/bank.entity';
import type {
  BankAccountFormParsed,
  BankAccountFormValues,
} from '../view-models/use-bank-account-form.view-model';

/** The bank of a new account: a HeroUI Select with a visible label, wired to react-hook-form. */
export function BankSelectField({
  control,
  banks,
}: {
  control: Control<BankAccountFormValues, unknown, BankAccountFormParsed>;
  banks: readonly Bank[];
}) {
  const t = useTranslations();
  return (
    <Controller
      control={control}
      name="bankCode"
      render={({ field, fieldState }) => (
        <Select
          name={field.name}
          value={field.value === '' ? null : field.value}
          onChange={(key) => field.onChange(key === null ? '' : String(key))}
          onBlur={field.onBlur}
          isInvalid={Boolean(fieldState.error)}
          validationBehavior="aria"
          placeholder={t('accounts.form.bankPlaceholder')}
          fullWidth
        >
          <Label>{t('accounts.form.bank')}</Label>
          <Select.Trigger id={fieldId('bankCode')} ref={field.ref} className="min-h-11">
            <Select.Value />
            <Select.Indicator />
          </Select.Trigger>
          <Select.Popover>
            <ListBox>
              {banks.map((bank) => (
                <ListBox.Item key={bank.code} id={bank.code} textValue={bank.name}>
                  {bank.name}
                  <ListBox.ItemIndicator />
                </ListBox.Item>
              ))}
            </ListBox>
          </Select.Popover>
          <FieldError>
            {fieldState.error?.message ? t(fieldState.error.message as never) : null}
          </FieldError>
        </Select>
      )}
    />
  );
}
