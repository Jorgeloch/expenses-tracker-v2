"""Exceções da etapa de extração de texto dos documentos."""


class FormatoNaoSuportado(Exception):
    """O formato (extensão) do documento não tem um extrator registrado."""


class ExtracaoError(Exception):
    """Falha ao ler o conteúdo do documento (arquivo inexistente, corrompido, etc.)."""
