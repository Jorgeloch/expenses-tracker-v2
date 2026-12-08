"""Porta de domínio para leitura do texto de uma fatura."""

from abc import ABC, abstractmethod

from src.domain.fatura import Fatura


class Extrator(ABC):
    """Lê o documento referenciado em uma `Fatura` e devolve suas linhas de texto bruto.

    Cada implementação trata um formato de arquivo (ex.: PDF). A interpretação das linhas
    fica a cargo de um `Interpretador`.
    """

    @abstractmethod
    def extrair(self, fatura: Fatura) -> list[str]:
        """Lê o documento referenciado em `fatura.caminho_documento`.

        Args:
            fatura: fatura cujo documento será lido.

        Returns:
            As linhas de texto do documento, na ordem de leitura, sem linhas vazias e com os
            espaços internos normalizados.

        Raises:
            ExtracaoError: se o documento não puder ser lido.
        """
        raise NotImplementedError()
