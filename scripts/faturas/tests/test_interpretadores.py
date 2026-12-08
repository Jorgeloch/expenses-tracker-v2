"""Testes dos interpretadores com linhas sintéticas que imitam o layout dos PDFs (sem dados reais)."""

from datetime import date
from decimal import Decimal

import pytest

from src.domain.enums.tipo_lancamento import TipoLancamento as T
from src.domain.exceptions.interpretador import LayoutNaoReconhecidoError
from src.infrastructure.interpretadores.interpretador_factory import InterpretadorFactory
from src.infrastructure.interpretadores.interpretador_inter import InterpretadorInter
from src.infrastructure.interpretadores.interpretador_nubank import InterpretadorNubank
from src.domain.value_objects.parcela import Parcela
from src.infrastructure.interpretadores.utils_brl import classificar, parse_valor

NUBANK: list[str] = [
    "Nu Pagamentos S.A. SAC 4020 0182",
    "FATURA 09 JAN 2027 EMISSÃO E ENVIO 01 JAN 2027",
    "01 DEZ •••• 1234 Ignorado antes da seção R$ 1,00",
    "TRANSAÇÕES DE 01 DEZ A 01 JAN",
    "Fulano R$ 200,00",
    "15 DEZ •••• 1234 Loja Teste - Parcela 2/3 R$ 1.234,56",
    "02 JAN •••• 5678 Padaria R$ 10,00",
    "Pagamentos e Financiamentos -R$ 50,00",
    "10 DEZ Pagamento em 10 DEZ −R$ 300,00",
    "10 DEZ Juros de atraso R$ 5,00",
    "Referente ao valor em aberto de R$ 2,00 de 10/12/2026 (Valor original:",
    "R$ 2,00)",
    "10 DEZ Crédito de atraso -R$ 7,00",
    "20 DEZ Beltrano Pix R$ 30,00",
]

INTER: list[str] = [
    "BANCO INTER S/A",
    "CARTÃO 5555****1111",
    "Data Movimentação Beneficiário Valor",
    "24 de dez. 2026 LOJA A (Parcela 02 de 04) - R$ 86,72",
    "15 de dez. 2026 PAGAMENTO ON LINE - + R$ 3.743,31",
    "15 de dez. 2026 ESTORNO LOJA - + R$ 9,00",
    "08 de jan. 2027 IOF - R$ 9,89",
    "Total CARTÃO 5555****1111 R$ 96,61",
    "CARTÃO 5555****2222",
    "03 de jan. 2027 LOJA B - R$ 1.000,00",
    "Próxima fatura",
    "05 de jan. 2027 NAO DEVE APARECER - R$ 1,00",
]


def test_nubank() -> None:
    """Seção de transações, ano anterior, parcelas, sinais `−`/`-`, linhas de detalhe e Pix."""
    linhas = InterpretadorNubank().interpretar(NUBANK)
    assert [l.descricao for l in linhas] == [
        "Loja Teste",
        "Padaria",
        "Pagamento em 10 DEZ",
        "Juros de atraso",
        "Crédito de atraso",
        "Beltrano Pix",
    ]
    loja = linhas[0]
    assert loja.data == date(2026, 12, 15)  # ano anterior ao da fatura
    assert loja.valor == Decimal("1234.56")
    assert loja.cartao == "1234"
    assert loja.parcela == Parcela(2, 3)
    assert linhas[1].data == date(2027, 1, 2)
    assert [l.tipo for l in linhas[2:]] == [T.PAGAMENTO, T.ENCARGO, T.ESTORNO, T.COMPRA]
    assert all(l.cartao is None for l in linhas[2:])
    assert all(l.banco == "nubank" for l in linhas)


def test_nubank_sem_cabecalho() -> None:
    """Sem o cabeçalho `FATURA DD MMM AAAA` não há como deduzir o ano."""
    with pytest.raises(LayoutNaoReconhecidoError):
        InterpretadorNubank().interpretar(NUBANK[2:])


def test_inter() -> None:
    """Troca de cartão entre seções, créditos com `+` e parada em `Próxima fatura`."""
    linhas = InterpretadorInter().interpretar(INTER)
    assert [(l.descricao, l.cartao, l.tipo) for l in linhas] == [
        ("LOJA A", "1111", T.COMPRA),
        ("PAGAMENTO ON LINE", "1111", T.PAGAMENTO),
        ("ESTORNO LOJA", "1111", T.ESTORNO),
        ("IOF", "1111", T.ENCARGO),
        ("LOJA B", "2222", T.COMPRA),
    ]
    assert linhas[0].data == date(2026, 12, 24)
    assert linhas[0].parcela == Parcela(2, 4)
    assert linhas[1].valor == Decimal("3743.31")
    assert linhas[4].parcela is None


def test_factory() -> None:
    """Cada layout tem exatamente um interpretador; nenhum ou vários é erro."""
    f = InterpretadorFactory()
    assert isinstance(f.para("\n".join(NUBANK)), InterpretadorNubank)
    assert isinstance(f.para("\n".join(INTER)), InterpretadorInter)
    # "internacional" não pode confundir o reconhecimento do Inter
    assert isinstance(f.para("Nu Pagamentos S.A.\nSaque internacional"), InterpretadorNubank)
    with pytest.raises(LayoutNaoReconhecidoError):
        f.para("texto qualquer")
    with pytest.raises(LayoutNaoReconhecidoError, match="ambíguo"):
        f.para("Nu Pagamentos S.A. BANCO INTER")


@pytest.mark.parametrize(
    "desc,credito,tipo",
    [
        ("Pagamento em 10 OUT", True, T.PAGAMENTO),
        ("DEB AUT PARCIAL", True, T.PAGAMENTO),
        ("Encerramento de dívida", True, T.ESTORNO),
        ("Parcelamento de Fatura", False, T.ENCARGO),
        ("ENCARGOS ROTATIVO", False, T.ENCARGO),
        ("Supermercado", False, T.COMPRA),
    ],
)
def test_classificar(desc: str, credito: bool, tipo: T) -> None:
    """Regras de classificação por descrição e sentido do valor."""
    assert classificar(desc, credito) is tipo


def test_parse_valor() -> None:
    """Valores no formato brasileiro."""
    assert parse_valor("3.368,83") == Decimal("3368.83")
    assert parse_valor("0,08") == Decimal("0.08")
