"""Exceções da etapa de interpretação do texto das faturas."""


class LayoutNaoReconhecidoError(Exception):
    """Nenhum interpretador (ou mais de um) reconhece o layout, ou falta uma parte obrigatória dele."""
