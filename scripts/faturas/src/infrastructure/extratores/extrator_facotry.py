"""Seleção do extrator adequado ao formato do documento."""

from pathlib import PurePosixPath
from typing import ClassVar

from src.domain.exceptions.extrator import FormatoNaoSuportado
from src.domain.extrator import Extrator
from src.domain.fatura import Fatura
from src.infrastructure.extratores.extrator_pdf import ExtratorPDF


class ExtratorFactory:
    """Escolhe o `Extrator` pela extensão do arquivo da fatura.

    Para suportar um novo formato, registre a classe em `_EXTRATORES`.
    """

    _EXTRATORES: ClassVar[dict[str, type[Extrator]]] = {
        ".pdf": ExtratorPDF,
    }

    def __init__(self) -> None:
        """Instancia uma vez cada extrator registrado."""
        self._instancias: dict[str, Extrator] = {
            extensao: classe() for extensao, classe in self._EXTRATORES.items()
        }

    def para(self, fatura: Fatura) -> Extrator:
        """Devolve o extrator para o documento da fatura.

        Raises:
            FormatoNaoSuportado: se nenhum extrator estiver registrado para a extensão.
        """
        ext = PurePosixPath(fatura.caminho_documento).suffix.lower()

        try:
            return self._instancias[ext]
        except KeyError:
            raise FormatoNaoSuportado(f"formato não suportado: {ext}") from None
