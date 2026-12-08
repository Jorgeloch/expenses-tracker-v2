"""Interpretador do layout de fatura do Nubank."""

import re
from datetime import date
from typing import Final, override

from src.domain.exceptions.interpretador import LayoutNaoReconhecidoError
from src.domain.value_objects.linha_fatura import LinhaFatura
from src.domain.value_objects.parcela import Parcela
from src.infrastructure.interpretadores.interpretador import Interpretador
from src.infrastructure.interpretadores.utils_brl import classificar, mes, parse_valor

_CABECALHO: Final = re.compile(r"^FATURA (\d{2}) ([A-Z]{3}) (\d{4})\b")
"""Cabeçalho de página com o vencimento, ex.: `FATURA 09 NOV 2026 EMISSÃO E ENVIO ...`."""

_INICIO_TRANSACOES: Final = "TRANSAÇÕES DE"
"""Título da seção de lançamentos; nada antes da primeira ocorrência é lançamento."""

_LINHA: Final = re.compile(
    r"^(\d{2}) ([A-Z]{3}) (?:•••• (\d{4}) )?(.+?) ([−-])?R\$ ([\d.]+,\d{2})$"
)
"""Lançamento: dia, mês, cartão (opcional), descrição, sinal de crédito (opcional) e valor.

Ex.: `01 OUT •••• 2265 Petrox - Parcela 2/2 R$ 98,16` ou `10 OUT Pagamento em 10 OUT −R$ 3.368,83`.
"""

_PARCELA: Final = re.compile(r" - Parcela (\d+)/(\d+)$")
"""Sufixo de parcela na descrição, ex.: ` - Parcela 2/12`."""


class InterpretadorNubank(Interpretador):
    """Interpreta faturas do Nubank.

    Particularidades do layout:
        - os lançamentos não trazem o ano, que vem do cabeçalho `FATURA DD MMM AAAA`;
        - lançamentos de cartão trazem `•••• NNNN`; Pix no crédito, juros e encargos não;
        - linhas de detalhe (`Referente ao...`, `• Saldo...`) não começam com data e são ignoradas.
    """

    BANCO = "nubank"

    @override
    def interpretar(self, linhas_fatura: list[str]) -> list[LinhaFatura]:
        """Lê os lançamentos que aparecem depois do primeiro título `TRANSAÇÕES DE`.

        Raises:
            LayoutNaoReconhecidoError: se o cabeçalho com a data da fatura não for encontrado.
        """
        mes_fatura, ano_fatura = self._mes_ano_fatura(linhas_fatura)
        resultado: list[LinhaFatura] = []
        em_transacoes = False

        for linha in linhas_fatura:
            if linha.startswith(_INICIO_TRANSACOES):
                em_transacoes = True
                continue
            if not em_transacoes:
                continue

            m = _LINHA.match(linha)
            if not m:
                continue

            dia, mes_txt, cartao, descricao, sinal, valor = m.groups()
            mes_txn = mes(mes_txt)
            # transações não trazem ano: mês posterior ao da fatura pertence ao ano anterior
            ano = ano_fatura - 1 if mes_txn > mes_fatura else ano_fatura

            parcela: Parcela | None = None
            if p := _PARCELA.search(descricao):
                atual, total = int(p.group(1)), int(p.group(2))
                if total > 1:
                    parcela = Parcela(atual, total)
                descricao = descricao[: p.start()]

            resultado.append(
                LinhaFatura(
                    banco=self.BANCO,
                    data=date(ano, mes_txn, int(dia)),
                    descricao=descricao.strip(),
                    valor=parse_valor(valor),
                    cartao=cartao,
                    tipo=classificar(descricao, credito=sinal is not None),
                    parcela=parcela,
                )
            )

        return resultado

    @override
    def reconhece(self, texto: str) -> bool:
        """Reconhece pela razão social do emissor, presente no rodapé das faturas."""
        return "Nu Pagamentos S.A." in texto

    @staticmethod
    def _mes_ano_fatura(linhas: list[str]) -> tuple[int, int]:
        """Devolve `(mês, ano)` do vencimento, lidos do cabeçalho `FATURA DD MMM AAAA`.

        Raises:
            LayoutNaoReconhecidoError: se nenhuma linha tiver o cabeçalho.
        """
        for linha in linhas:
            if m := _CABECALHO.match(linha):
                return mes(m.group(2)), int(m.group(3))
        raise LayoutNaoReconhecidoError("cabeçalho 'FATURA DD MMM AAAA' não encontrado")
