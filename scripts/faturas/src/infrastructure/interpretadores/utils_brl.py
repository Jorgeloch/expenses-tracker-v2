"""Funções compartilhadas pelos interpretadores: datas e valores em pt-BR e classificação."""

from decimal import Decimal
from typing import Final

from src.domain.enums.tipo_lancamento import TipoLancamento

MESES: Final[dict[str, int]] = {
    "jan": 1,
    "fev": 2,
    "mar": 3,
    "abr": 4,
    "mai": 5,
    "jun": 6,
    "jul": 7,
    "ago": 8,
    "set": 9,
    "out": 10,
    "nov": 11,
    "dez": 12,
}
"""Abreviação do mês em português (minúscula) -> número do mês."""

_PREFIXOS_PAGAMENTO: Final[tuple[str, ...]] = ("pagamento", "deb aut")
"""Início da descrição (minúscula) de créditos que são pagamento da fatura."""

_PALAVRAS_ENCARGO: Final[tuple[str, ...]] = (
    "iof",
    "juros",
    "multa",
    "encargos",
    "rotativo",
    "saldo em atraso",
    "parcelamento de fatura",
)
"""Trechos da descrição (minúscula) que identificam débitos financeiros."""


def mes(abreviacao: str) -> int:
    """Converte a abreviação do mês em português para o número do mês.

    Args:
        abreviacao: três letras, em qualquer caixa (ex.: `OUT`, `out`).

    Raises:
        KeyError: se a abreviação não for um mês válido.

    Example:
        >>> mes("OUT")
        10
    """
    return MESES[abreviacao.lower()]


def parse_valor(texto: str) -> Decimal:
    """Converte um valor no formato brasileiro, sem o `R$`, para `Decimal`.

    Example:
        >>> parse_valor("3.368,83")
        Decimal('3368.83')
    """
    return Decimal(texto.replace(".", "").replace(",", "."))


def classificar(descricao: str, credito: bool) -> TipoLancamento:
    """Define o tipo de um lançamento a partir da descrição e do sentido do valor.

    Regras:
        - crédito que começa com "pagamento" ou "deb aut" -> `PAGAMENTO`
        - qualquer outro crédito -> `ESTORNO`
        - débito cuja descrição contém um termo financeiro (IOF, juros, multa...) -> `ENCARGO`
        - qualquer outro débito -> `COMPRA`

    Args:
        descricao: descrição do lançamento, sem o sufixo de parcela.
        credito: `True` se a fatura mostra o valor como crédito (sinal `−` ou `+`).
    """
    desc = descricao.lower()
    if credito:
        if desc.startswith(_PREFIXOS_PAGAMENTO):
            return TipoLancamento.PAGAMENTO
        return TipoLancamento.ESTORNO
    if any(p in desc for p in _PALAVRAS_ENCARGO):
        return TipoLancamento.ENCARGO
    return TipoLancamento.COMPRA
