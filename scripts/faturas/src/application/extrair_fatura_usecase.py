"""Caso de uso: transformar faturas em um CSV de lançamentos."""

from pathlib import Path

from src.domain.enums.tipo_lancamento import TipoLancamento
from src.domain.fatura import Fatura
from src.domain.value_objects.linha_fatura import LinhaFatura
from src.infrastructure.escritores.escritor_csv import EscritorCSV
from src.infrastructure.extratores.extrator_facotry import ExtratorFactory
from src.infrastructure.interpretadores.interpretador_factory import (
    InterpretadorFactory,
)


class ExtrairFaturaUseCase:
    """Orquestra extração, interpretação e gravação das faturas.

    Fluxo por documento: `Extrator` (texto bruto) -> `Interpretador` (lançamentos)
    -> filtro de pagamentos -> `EscritorCSV`.
    """

    def __init__(
        self,
        extrator_factory: ExtratorFactory,
        interpretador_factory: InterpretadorFactory,
        escritor: EscritorCSV,
    ) -> None:
        """
        Args:
            extrator_factory: escolhe o extrator pelo formato do arquivo.
            interpretador_factory: escolhe o interpretador pelo layout do banco.
            escritor: grava o CSV de saída.
        """
        self._extratores: ExtratorFactory = extrator_factory
        self._interpretadores: InterpretadorFactory = interpretador_factory
        self._escritor: EscritorCSV = escritor

    def _ler(self, caminho: str) -> list[LinhaFatura]:
        """Lê uma fatura e devolve todos os seus lançamentos, incluindo pagamentos.

        Raises:
            FormatoNaoSuportado: se o formato do arquivo não for suportado.
            ExtracaoError: se o arquivo não puder ser lido.
            LayoutNaoReconhecidoError: se o layout do banco não for reconhecido.
        """
        fatura = Fatura(caminho)
        linhas = self._extratores.para(fatura).extrair(fatura)
        interpretador = self._interpretadores.para("\n".join(linhas))
        return interpretador.interpretar(linhas)

    def executar(self, caminhos: list[str], destino: Path) -> int:
        """Lê todas as faturas e grava um único CSV, sem os pagamentos de fatura anterior.

        Args:
            caminhos: caminhos das faturas, de qualquer banco suportado.
            destino: arquivo CSV a ser criado ou sobrescrito.

        Returns:
            Quantidade de lançamentos gravados.

        Raises:
            Os mesmos erros de `_ler`; nesse caso o CSV não é gravado.
        """
        linhas = [
            linha
            for caminho in caminhos
            for linha in self._ler(caminho)
            if linha.tipo is not TipoLancamento.PAGAMENTO
        ]
        return self._escritor.escrever(linhas, destino)
