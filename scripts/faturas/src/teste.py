"""Ferramenta de depuração: imprime as linhas de texto extraídas de um PDF.

Útil para estudar o layout de um banco novo antes de escrever seu `Interpretador`.

Uso:
    python -m src.teste fatura.pdf
"""

import sys

from src.domain.fatura import Fatura
from src.infrastructure.extratores.extrator_pdf import ExtratorPDF


def main() -> None:
    """Imprime no stdout cada linha extraída do PDF passado como argumento."""
    if len(sys.argv) < 2:
        print(__doc__, file=sys.stderr)
        sys.exit(1)

    for linha in ExtratorPDF().extrair(Fatura(sys.argv[1])):
        print(linha)


if __name__ == "__main__":
    main()
