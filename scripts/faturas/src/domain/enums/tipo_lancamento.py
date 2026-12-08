"""Tipos de lançamento de uma fatura."""

from enum import Enum


class TipoLancamento(Enum):
    """Natureza de um lançamento. O valor de cada membro é o que vai para a coluna `type` do CSV."""

    COMPRA = "compra"
    """Débito comum: compras no cartão e Pix no crédito."""
    ESTORNO = "estorno"
    """Crédito que não é pagamento: estornos, créditos de atraso e encerramentos de dívida."""
    PAGAMENTO = "pagamento"
    """Pagamento da fatura anterior; não é exportado para o CSV."""
    ENCARGO = "encargo"
    """Débito financeiro: juros, multas, IOF, rotativo e parcelamento de fatura."""
