titulo: Multímetro e conserto passo a passo
tema: Eletrônica e energia
resumo: Medir, achar o defeito e reaproveitar componentes.
ordem: 31
---
## Medir

- **Tensão:** pontas em **paralelo** com o circuito ligado. Comece na escala mais alta.
- **Resistência e continuidade:** sempre com o circuito **desligado e descarregado**.
- **Corrente:** em **série**, abrindo o circuito, com a ponta vermelha na entrada de ampères. **Volte a ponta ao lugar depois**, senão a próxima medida de tensão vira um curto.

## Roteiro de defeito

1. **Olhe e cheire:** fusível, fio solto, queimado, capacitor estufado, ferrugem.
2. **Chega energia?** Meça na tomada, no cabo, depois da chave, no fusível, na saída da fonte.
3. **Divida ao meio:** ache o ponto em que está certo antes e errado depois.
4. **Mexa nos cabos** com cuidado: defeito que vai e volta é mau contato.
5. Troque uma coisa por vez.

A maior parte dos defeitos é cabo, conector, chave, fusível, bateria, solda trincada ou capacitor da fonte.

## Testar componentes, fora da placa

| Peça | Como testar | Ruim quando |
|---|---|---|
| Fusível | continuidade | não apita |
| Resistor | ohms | muito diferente do código |
| Diodo | modo diodo | conduz nos dois sentidos ou em nenhum (bom: 0,5 a 0,7 V em um) |
| LED | modo diodo | não acende nem fraco |
| Transistor NPN | base para coletor e base para emissor | não marca cerca de 0,6 V nos dois |
| Capacitor | capacitância | valor baixo, estufado, em curto |
| Motor DC | ohms | circuito aberto |

## Cores do resistor

Preto 0, marrom 1, vermelho 2, laranja 3, amarelo 4, verde 5, azul 6, violeta 7, cinza 8, branco 9. As duas primeiras faixas são os números; a terceira, quantos zeros.

Amarelo, violeta, vermelho = 4, 7, dois zeros = **4.700 Ω**.

## Soldar

1. Limpe e estanhe a ponta (cerca de 350 °C com solda de estanho e chumbo).
2. Aqueça **a peça e a ilha juntas** por 1 a 2 segundos.
3. Encoste a solda **na junta, não no ferro**.
4. Tire a solda, depois o ferro. Não mexa até esfriar.

Boa solda brilha e tem forma de vulcão. Bolinha fosca é solda fria. Ventile, e lave as mãos se houver chumbo.

**Sem ferro de solda:** fio grosso de cobre preso num cabo de madeira e aquecido na chama. Ou torça bem, prenda com parafuso e isole.

## O que vale guardar

- **Carregador e fonte:** saídas de 5 V e 12 V, diodos, capacitores.
- **Notebook velho:** células 18650 (só com a proteção correta), tela, ventoinha, alto-falantes.
- **Impressora:** motores, eixos, engrenagens, sensores.
- **Roteador:** muitos funcionam direto em 12 V.
- **UPS (nobreak):** bateria selada de 12 V e inversor.
- **Carro:** alternador, bateria, relés, faróis, fusíveis.
