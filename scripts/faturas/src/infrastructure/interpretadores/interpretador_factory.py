"""Seleção do interpretador adequado ao layout da fatura."""

from typing import ClassVar, final

from src.domain.exceptions.interpretador import LayoutNaoReconhecidoError
from src.infrastructure.interpretadores.interpretador import Interpretador
from src.infrastructure.interpretadores.interpretador_inter import InterpretadorInter
from src.infrastructure.interpretadores.interpretador_nubank import (
    InterpretadorNubank,
)


@final
class InterpretadorFactory:
    """Escolhe o `Interpretador` cujo `reconhece` aceita o texto da fatura.

    Para suportar um novo banco, registre a classe em `_INTERPRETADORES`.
    """

    _INTERPRETADORES: ClassVar[tuple[type[Interpretador], ...]] = (
        InterpretadorNubank,
        InterpretadorInter,
    )

    def __init__(self) -> None:
        """Instancia uma vez cada interpretador registrado."""
        self._instancias: tuple[Interpretador, ...] = tuple(
            classe() for classe in self._INTERPRETADORES
        )

    def para(self, texto: str) -> Interpretador:
        """Devolve o único interpretador que reconhece o texto.

        Args:
            texto: texto completo da fatura (linhas unidas por `\\n`).

        Raises:
            LayoutNaoReconhecidoError: se nenhum interpretador reconhecer o texto, ou se mais
                de um reconhecer (layout ambíguo).
        """
        candidatos = [i for i in self._instancias if i.reconhece(texto)]
        if not candidatos:
            raise LayoutNaoReconhecidoError(f"Layout não reconhecido: {texto[:200]!r}")
        if len(candidatos) > 1:
            nomes = ", ".join(type(i).__name__ for i in candidatos)
            raise LayoutNaoReconhecidoError(
                f"Layout ambíguo, pode ser resolvido por mais de uma classe: {nomes}"
            )
        return candidatos[0]
