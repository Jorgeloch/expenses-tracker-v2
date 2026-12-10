export interface Card {
  readonly id: string;
  readonly bankAccountId: string;
  readonly lastDigits: string;
  readonly nickname: string | null;
}
