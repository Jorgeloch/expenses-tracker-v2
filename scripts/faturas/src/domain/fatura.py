"""Entidade que representa um documento de fatura a ser processado."""

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class Fatura:
    """Referência a um documento de fatura de cartão de crédito.

    Attributes:
        caminho_documento: caminho do arquivo da fatura (ex.: um PDF baixado do banco).
    """

    caminho_documento: str
