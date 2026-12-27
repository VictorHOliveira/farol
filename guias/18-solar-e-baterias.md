titulo: Energia solar e baterias de 12 V
tema: Eletrônica e energia
resumo: Dimensionar e montar um sistema pequeno sem estragar a bateria.
ordem: 32
---
## O caminho da energia

**Painel → controlador de carga → bateria (com fusível) → aparelhos.** Não pule o controlador.

## Dimensionar em 4 contas

1. **Consumo do dia:** some watts × horas. Ex.: 2 lâmpadas de 5 W por 5 h (50 Wh), rádio (20 Wh), dois celulares (30 Wh) = **100 Wh**.
2. **Bateria:** consumo × dias de reserva ÷ parte utilizável ÷ 12. Dois dias com chumbo-ácido (50%): 100 × 2 ÷ 0,5 ÷ 12 = **33 Ah**. Com LiFePO4 (80%): 21 Ah.
3. **Painel:** consumo ÷ horas de sol forte ÷ 0,7. Com 3 h no inverno: 100 ÷ 3 ÷ 0,7 = **48 W**. Dobre se puder.
4. **Controlador:** watts do painel ÷ 12 × 1,25. Ex.: 100 W pede **cerca de 10 A**.

A calculadora da página **Ferramentas** faz essas contas.

## Montar, nesta ordem

1. Bateria no controlador (com fusível perto do polo positivo).
2. Painel no controlador.
3. Aparelhos.

Para desmontar, faça o inverso. Controlador ligado ao painel sem bateria pode queimar.

## Posição do painel

Voltado para o **sul**. Inclinação de 35 a 40° para o ano todo, ou cerca de 55 a 60° no inverno. Conte com 2 a 3 horas de sol forte por dia em dezembro e 6 a 7 em julho. **Uma sombra pequena derruba quase tudo.** Limpe a poeira.

## Carga da bateria de chumbo de 12 V, em repouso

| Tensão | Carga |
|---|---|
| 12,7 V | 100% |
| 12,4 V | 75% |
| 12,2 V | 50% |
| 12,0 V | 25% |
| 11,8 V | vazia |

- Não passe de 50% de uso, e recarregue no mesmo dia. Parada e vazia, ela sulfata.
- Bateria de carro serve em emergência, mas estraga rápido com descargas profundas.
- Carregando, **solta hidrogênio, que explode**. Lugar ventilado, longe de faísca. O ácido queima: óculos e muita água.

## Lítio

- Íon de lítio: máximo de **4,2 V** por célula, mínimo de cerca de 3,0 V. LiFePO4: máximo de **3,65 V**.
- **Sempre com BMS (placa de proteção) e carregador próprio.** Sobrecarga causa incêndio.
- Não carregue abaixo de 0 °C.
- Célula estufada, amassada ou abaixo de 2,5 V: descarte. Não tente ressuscitar.

## Carregar telemóvel (celular) de uma bateria 12 V

Use um **conversor buck de 12 para 5 V** ou um carregador veicular. Nunca ligue 12 V direto num cabo USB.

## Sem painel

- Alternador de carro precisa de 1.500 rpm ou mais e de excitação. Com motor a gasolina, sempre ao ar livre.
- Motor DC de ímã permanente (esteira, patinete) gera quando girado. Ponha um **diodo** para a bateria não fazê-lo girar.
- Pedalando, uma pessoa mantém de 50 a 100 W. Dá para telemóvel e luz, não para frigorífico.
