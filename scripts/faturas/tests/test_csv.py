"""Testes do escritor de CSV e do caso de uso."""

from datetime import date
from decimal import Decimal
from pathlib import Path

import pytest

from src.application.extrair_fatura_usecase import ExtrairFaturaUseCase
from src.domain.enums.tipo_lancamento import TipoLancamento as T
from src.domain.value_objects.linha_fatura import LinhaFatura
from src.domain.value_objects.parcela import Parcela
from src.infrastructure.escritores.escritor_csv import EscritorCSV
from src.infrastructure.extratores.extrator_facotry import ExtratorFactory
from src.infrastructure.interpretadores.interpretador_factory import InterpretadorFactory


def test_escritor_csv(tmp_path: Path) -> None:
    """Formato de cada coluna, campos vazios e escape de vírgulas na descrição."""
    destino = tmp_path / "out.csv"
    linhas = [
        LinhaFatura(
            "nubank", date(2026, 10, 1), "Loja, com vírgula", Decimal("98.1"), "2265",
            T.COMPRA, Parcela(2, 12),
        ),
        LinhaFatura("inter", date(2026, 11, 8), "IOF", Decimal("9.89"), None, T.ENCARGO),
    ]
    assert EscritorCSV().escrever(linhas, destino) == 2
    assert destino.read_text(encoding="utf-8").splitlines() == [
        "bank,date,value,description,card,installments,type",
        'nubank,2026-10-01,98.10,"Loja, com vírgula",2265,2/12,compra',
        "inter,2026-11-08,9.89,IOF,,,encargo",
    ]


def test_use_case_remove_pagamentos(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    """Pagamentos ficam fora do CSV; os lançamentos de todas as faturas são somados."""
    linhas = [
        LinhaFatura("inter", date(2026, 1, 1), "LOJA", Decimal("1"), "1111", T.COMPRA),
        LinhaFatura("inter", date(2026, 1, 1), "PAGAMENTO", Decimal("1"), "1111", T.PAGAMENTO),
        LinhaFatura("inter", date(2026, 1, 1), "ESTORNO", Decimal("1"), "1111", T.ESTORNO),
    ]
    uc = ExtrairFaturaUseCase(ExtratorFactory(), InterpretadorFactory(), EscritorCSV())
    monkeypatch.setattr(uc, "_ler", lambda caminho: linhas)
    assert uc.executar(["a.pdf", "b.pdf"], tmp_path / "out.csv") == 4
