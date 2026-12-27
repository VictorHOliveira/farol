titulo: Circuitos simples que resolvem
tema: Eletrônica e energia
resumo: LED, fonte de 5 V, sensor, relé e alarme com peças comuns.
ordem: 33
---
## LED com resistor

`R = (tensão da fonte − tensão do LED) ÷ corrente`

Tensão do LED: vermelho e amarelo 2 V; verde, azul e branco 3 a 3,2 V. Use 0,015 A (15 mA).

Exemplo: branco em 12 V: (12 − 3) ÷ 0,015 = **600 Ω**, use 680. Ou ponha **3 brancos em série** com 220 Ω e aproveite melhor a bateria. A perna comprida do LED é o positivo.

## Fonte de 5 V a partir de 12 V

- **7805** (visto de frente: entrada, terra, saída), com 0,33 µF na entrada e 0,1 µF na saída. Aguenta 1 A só com dissipador, porque perde 7 V em calor.
- **Módulo buck (LM2596, MP1584):** muito mais eficiente. **Ajuste a saída com o multímetro antes de ligar o aparelho.**

## Divisor de tensão

Dois resistores em série: `Vsaída = Vin × R2 ÷ (R1 + R2)`. Serve para medir ou dar um sinal, **não para alimentar** aparelho.

## Transistor como chave

NPN (BC337, 2N2222) comandando uma carga de até cerca de 0,5 A em 12 V:

- Emissor no negativo.
- Coletor na carga, e a carga no positivo.
- Sinal na base através de 1 kΩ.
- Motor ou relé: **diodo 1N4007 em paralelo com a carga, faixa no positivo**, para matar o pico que queima o transistor.

Para correntes maiores, MOSFET de nível lógico (IRLZ44N): porta no sinal com 10 kΩ para o negativo.

## Luz que acende ao escurecer

Em 12 V: resistor de **100 kΩ** do positivo à base do BC337, e **LDR** da base ao negativo. No claro o LDR desvia a corrente; no escuro o transistor liga. Carga leve, como LEDs. Troque os 100 kΩ por um potenciômetro com 10 kΩ em série para regular.

## Alarme de fio rompido

Fio fino da base do BC337 ao negativo; **10 kΩ** da base ao positivo; buzzer de 12 V entre positivo e coletor. Enquanto o fio está inteiro, fica mudo. Rompeu, toca.

## Alarme de água

Dois fios desencapados, um no positivo e outro na base do NPN **através de 10 kΩ**. Água une os dois e o buzzer toca.

## Antes de ligar qualquer montagem

1. Confira a polaridade duas vezes.
2. Meça a resistência entre positivo e negativo: perto de zero é curto.
3. Ligue a primeira vez com **fusível pequeno** ou uma lâmpada de 12 V em série. Se a lâmpada acende forte, há curto.
4. Encoste o dedo com cuidado, em baixa tensão: o que esquenta rápido está errado.
