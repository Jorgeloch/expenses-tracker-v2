"""Gravação dos lançamentos no CSV consumido pelo `core`."""

import csv
from collections.abc import Iterable
from pathlib import Path
from typing import Final

from src.domain.value_objects.linha_fatura import LinhaFatura

COLUNAS: Final[tuple[str, ...]] = (
    "bank",
    "date",
    "value",
    "description",
    "card",
    "installments",
    "type",
)
"""Cabeçalho do CSV, na ordem das colunas."""


class EscritorCSV:
    """Grava lançamentos em CSV (UTF-8, separador vírgula).

    Formato de cada coluna:
        - `date`: ISO `AAAA-MM-DD`
        - `value`: decimal com ponto e 2 casas, sempre positivo (ex.: `98.16`)
        - `card`: últimos 4 dígitos, ou vazio
        - `installments`: `atual/total` (ex.: `2/12`), ou vazio
        - `type`: valor de `TipoLancamento` (ex.: `compra`)
    """

    def escrever(self, linhas: Iterable[LinhaFatura], destino: Path) -> int:
        """Sobrescreve `destino` com o cabeçalho e uma linha por lançamento.

        Returns:
            Quantidade de lançamentos gravados (sem contar o cabeçalho).
        """
        total = 0
        with destino.open("w", newline="", encoding="utf-8") as f:
            writer = csv.writer(f)
            writer.writerow(COLUNAS)
            for linha in linhas:
                writer.writerow(
                    (
                        linha.banco,
                        linha.data.isoformat(),
                        f"{linha.valor:.2f}",
                        linha.descricao,
                        linha.cartao or "",
                        str(linha.parcela) if linha.parcela else "",
                        linha.tipo.value,
                    )
                )
                total += 1
        return total
