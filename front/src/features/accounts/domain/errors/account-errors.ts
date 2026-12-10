import { ConflictError } from '@/shared/domain/app-error';

/** Core refuses to delete an account that still has expenses or recurring expenses (409). */
export class AccountInUseError extends ConflictError {}

/** The account already has a live card with those last digits (409). */
export class DuplicateCardDigitsError extends ConflictError {}
