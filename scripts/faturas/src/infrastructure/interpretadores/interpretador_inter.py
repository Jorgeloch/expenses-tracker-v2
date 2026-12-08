"""Interpretador do layout de fatura do Banco Inter."""

import re
from datetime import date
from typing import Final, override

from src.domain.value_objects.linha_fatura import LinhaFatura
from src.domain.value_objects.parcela import Parcela
from src.infrastructure.interpretadores.interpretador import Interpretador
from src.infrastructure.interpretadores.utils_brl import classificar, mes, parse_valor

_CARTAO: Final = re.compile(r"^CARTÃO \d{4}\*{4}(\d{4})$")
"""Cabeçalho de seção de cartão, ex.: `CARTÃO 5555****2842`. Repete a cada quebra de página."""

_FIM: Final = "Próxima fatura"
"""Início da prévia da próxima fatura; a leitura para aqui."""

_LINHA: Final = re.compile(
    r"^(\d{2}) de ([a-z]{3})\. (\d{4}) (.+?) - (\+ )?R\$ ([\d.]+,\d{2})$"
)
"""Lançamento: dia, mês, ano, descrição, sinal de crédito (opcional) e valor.

Ex.: `24 de set. 2026 OIE MAMAE (Parcela 02 de 04) - R$ 86,72` ou
`15 de out. 2026 PAGAMENTO ON LINE - + R$ 3.743,31`.
"""

_PARCELA: Final = re.compile(r" \(Parcela (\d+) de (\d+)\)$")
"""Sufixo de parcela na descrição, ex.: ` (Parcela 02 de 04)`."""


class InterpretadorInter(Interpretador):
    """Interpreta faturas do Banco Inter.

    Particularidades do layout:
        - os lançamentos ficam agrupados em seções `CARTÃO NNNN****NNNN`;
        - créditos aparecem com `+` antes do `R$`;
        - a linha `Total CARTÃO ...` soma apenas os débitos da seção.
    """

    BANCO = "inter"

    @override
    def interpretar(self, linhas_fatura: list[str]) -> list[LinhaFatura]:
        """Lê os lançamentos até `Próxima fatura`, associando cada um ao último cartão visto."""
        resultado: list[LinhaFatura] = []
        cartao: str | None = None

        for linha in linhas_fatura:
            if linha.startswith(_FIM):
                break
            if c := _CARTAO.match(linha):
                cartao = c.group(1)
                continue

            m = _LINHA.match(linha)
            if not m:
                continue

            dia, mes_txt, ano, descricao, credito, valor = m.groups()

            parcela: Parcela | None = None
            if p := _PARCELA.search(descricao):
                atual, total = int(p.group(1)), int(p.group(2))
                if total > 1:
                    parcela = Parcela(atual, total)
                descricao = descricao[: p.start()]

            resultado.append(
                LinhaFatura(
                    banco=self.BANCO,
                    data=date(int(ano), mes(mes_txt), int(dia)),
                    descricao=descricao.strip(),
                    valor=parse_valor(valor),
                    cartao=cartao,
                    tipo=classificar(descricao, credito=credito is not None),
                    parcela=parcela,
                )
            )

        return resultado

    @override
    def reconhece(self, texto: str) -> bool:
        """Reconhece pelo nome do banco no boleto ou pelo site no rodapé.

        Não basta procurar "inter": a palavra "internacional" aparece em faturas de outros bancos.
        """
        return "BANCO INTER" in texto or "bancointer.com.br" in texto
