"""Extrator de texto de faturas em PDF."""

from typing import override

from pypdf import PdfReader
from pypdf.errors import PyPdfError

from src.domain.exceptions.extrator import ExtracaoError
from src.domain.extrator import Extrator
from src.domain.fatura import Fatura


class ExtratorPDF(Extrator):
    """Extrai o texto de PDFs com o pypdf em modo `layout`.

    O modo `layout` preserva a ordem visual das colunas, o que mantém data, descrição e valor
    de cada lançamento na mesma linha.
    """

    @override
    def extrair(self, fatura: Fatura) -> list[str]:
        """Lê todas as páginas do PDF e devolve as linhas não vazias, com espaços colapsados.

        Raises:
            ExtracaoError: se o arquivo não existir ou não for um PDF válido.
        """
        try:
            reader = PdfReader(fatura.caminho_documento)
            linhas: list[str] = []
            for page in reader.pages:
                texto: str = page.extract_text(extraction_mode="layout") or ""
                for linha in texto.splitlines():
                    linha = " ".join(linha.split())
                    if linha:
                        linhas.append(linha)
            return linhas
        except (OSError, PyPdfError) as e:
            raise ExtracaoError(f"falha ao ler {fatura.caminho_documento}: {e}") from e
