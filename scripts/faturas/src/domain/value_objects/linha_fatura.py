"""Value object de um lançamento lido de uma fatura."""

from dataclasses import dataclass
from datetime import date
from decimal import Decimal

from src.domain.enums.tipo_lancamento import TipoLancamento
from src.domain.value_objects.parcela import Parcela


@dataclass(slots=True, frozen=True)
class LinhaFatura:
    """Um lançamento de uma fatura, já normalizado e independente do banco de origem.

    Attributes:
        banco: identificador do banco emissor (ex.: `nubank`, `inter`).
        data: data do lançamento.
        descricao: descrição do lançamento, sem o sufixo de parcela.
        valor: valor em reais, sempre positivo; o sentido (débito ou crédito) vem de `tipo`.
        cartao: últimos 4 dígitos do cartão, ou `None` quando o lançamento não pertence a
            um cartão (ex.: Pix no crédito, juros e encargos da fatura).
        tipo: natureza do lançamento (compra, estorno, pagamento ou encargo).
        parcela: parcela, quando o lançamento faz parte de uma compra parcelada.
        valor_original: valor na moeda original, para compras internacionais.
        moeda_original: código da moeda original, para compras internacionais.
    """

    banco: str
    data: date
    descricao: str
    valor: Decimal
    cartao: str | None = None
    tipo: TipoLancamento = TipoLancamento.COMPRA
    parcela: Parcela | None = None
    valor_original: Decimal | None = None
    moeda_original: str | None = None

    def __post_init__(self) -> None:
        """Garante que o valor é positivo.

        Raises:
            ValueError: se `valor` for negativo.
        """
        if self.valor < 0:
            raise ValueError("o valor da linha deve ser positivo; use `tipo` para indicar créditos")
