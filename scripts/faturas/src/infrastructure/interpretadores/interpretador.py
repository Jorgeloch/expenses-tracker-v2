"""Contrato dos interpretadores de layout de fatura."""

from abc import ABC, abstractmethod
from typing import ClassVar

from src.domain.value_objects.linha_fatura import LinhaFatura


class Interpretador(ABC):
    """Converte as linhas de texto de uma fatura de um banco específico em `LinhaFatura`.

    Cada subclasse conhece o layout de um banco e deve ser registrada em
    `InterpretadorFactory._INTERPRETADORES`.

    Attributes:
        BANCO: identificador do banco, gravado na coluna `bank` do CSV.
    """

    BANCO: ClassVar[str]

    @abstractmethod
    def interpretar(self, linhas_fatura: list[str]) -> list[LinhaFatura]:
        """Converte as linhas de texto em lançamentos.

        Args:
            linhas_fatura: linhas devolvidas por um `Extrator`.

        Returns:
            Todos os lançamentos encontrados, na ordem da fatura, incluindo pagamentos.

        Raises:
            LayoutNaoReconhecidoError: se faltar uma parte obrigatória do layout.
        """
        raise NotImplementedError()

    @abstractmethod
    def reconhece(self, texto: str) -> bool:
        """Indica se o texto completo da fatura pertence ao layout deste interpretador."""
        raise NotImplementedError()
