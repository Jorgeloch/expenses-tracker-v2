"""Value object de parcela de uma compra parcelada."""

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class Parcela:
    """Posição de um lançamento dentro de uma compra parcelada (ex.: 2 de 12).

    Attributes:
        atual: número da parcela cobrada nesta fatura (começa em 1).
        total: quantidade total de parcelas da compra (maior que 1).
    """

    atual: int
    total: int

    def __post_init__(self) -> None:
        """Valida os limites da parcela.

        Raises:
            ValueError: se `total <= 1`, `atual < 1` ou `atual > total`.
        """
        if self.total <= 1:
            raise ValueError("o número de parcelas deve ser maior que 1")
        if self.atual < 1:
            raise ValueError("a parcela atual deve ser maior ou igual a 1")
        if self.atual > self.total:
            raise ValueError("a parcela atual não pode ser maior que o total")

    def __str__(self) -> str:
        """Formato usado no CSV: `atual/total` (ex.: `2/12`)."""
        return f"{self.atual}/{self.total}"
