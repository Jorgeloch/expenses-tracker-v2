"""CLI: converte faturas de cartão (PDF) em um CSV temporário para o `core`.

Uso:
    python -m src.main fatura1.pdf [fatura2.pdf ...] [-o saida.csv]

O caminho do CSV é impresso no stdout; mensagens e erros vão para o stderr.
"""

import argparse
import sys
import tempfile
from pathlib import Path

from src.application.extrair_fatura_usecase import ExtrairFaturaUseCase
from src.infrastructure.escritores.escritor_csv import EscritorCSV
from src.infrastructure.extratores.extrator_facotry import ExtratorFactory
from src.infrastructure.interpretadores.interpretador_factory import InterpretadorFactory


def _destino_temporario() -> Path:
    """Cria um arquivo temporário vazio que persiste após o fim do processo."""
    with tempfile.NamedTemporaryFile(prefix="faturas_", suffix=".csv", delete=False) as f:
        return Path(f.name)


def main(argv: list[str] | None = None) -> int:
    """Executa a CLI.

    Args:
        argv: argumentos da linha de comando; `None` usa `sys.argv[1:]`.

    Returns:
        Código de saída: 0 em sucesso, 1 em erro.
    """
    parser = argparse.ArgumentParser(
        description="Extrai lançamentos de faturas de cartão (PDF) para um CSV."
    )
    parser.add_argument("pdfs", nargs="+", help="caminhos das faturas")
    parser.add_argument(
        "-o", "--output", type=Path, help="CSV de saída (padrão: arquivo temporário)"
    )
    args = parser.parse_args(argv)
    pdfs: list[str] = args.pdfs
    destino: Path = args.output or _destino_temporario()

    use_case = ExtrairFaturaUseCase(ExtratorFactory(), InterpretadorFactory(), EscritorCSV())
    try:
        total = use_case.executar(pdfs, destino)
    except Exception as e:
        print(f"erro: {e}", file=sys.stderr)
        return 1

    print(f"{total} lançamentos", file=sys.stderr)
    print(destino)
    return 0


if __name__ == "__main__":
    sys.exit(main())
