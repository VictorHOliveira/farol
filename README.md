# Farol

Conhecimento, mapas e IA que funcionam **sem internet**, direto de um pendrive. Não precisa instalar nada: abre no navegador, no Windows, Mac ou Linux.

Feito para emergências e apagões, com conteúdo adaptado para **Portugal**. Inspirado na ideia do [Project N.O.M.A.D.](https://github.com/Crosstalk-Solutions/project-nomad), sem ligação com ele.

| Início | Ajuda passo a passo | Kit de emergência |
|---|---|---|
| ![Tela inicial com os telefones de emergência](imagens/inicio.png) | ![Ritmo da massagem cardíaca](imagens/assistente.png) | ![Dias de água e comida](imagens/kit.png) |

> [!WARNING]
> **Os guias de saúde e a ajuda passo a passo não foram revisados por um profissional.** Não substituem o 112, um médico nem um curso de primeiros socorros. A IA erra.

## O que tem

- **29 guias em português:** primeiros socorros, água, abrigo, sismo, incêndio, apagão, eletrônica, energia solar, rádio
- **Ajuda passo a passo** em emergências, com ritmo para massagem cardíaca
- **Biblioteca:** Wikipédia, medicina, iFixit e manuais, pelo [Kiwix](https://kiwix.org)
- **Mapas** com ruas, hospitais, farmácias e água, do OpenStreetMap
- **IA local**, que consulta o acervo e mostra as fontes, pelo [llama.cpp](https://github.com/ggml-org/llama.cpp)
- **Casa:** ficha da família, controle do kit e mural de recados
- **Uso no celular** pelo Wi-Fi, com senha opcional
- **Conferência de arquivos** e segunda cópia

Os guias, a ajuda passo a passo e um mapa-múndi básico já vêm prontos. O resto se baixa uma vez, com internet, na página **Baixar**.

## Usar

1. Formate um pendrive em **exFAT**. 32 GB bastam para começar; 128 GB dá folga. Formatar apaga tudo o que há nele.
2. Baixe o `Farol.zip` em [**Releases**](https://github.com/VictorHOliveira/farol/releases/latest) e extraia **tudo** para o pendrive.
3. Abra:
   - **Windows:** `Farol.exe`. Ele fica num ícone perto do relógio, com **Abrir** e **Encerrar**
   - **Mac:** `Abrir no Mac.command`
   - **Linux:** `sh abrir-no-linux.sh`

O programa não tem assinatura paga, então o Windows e o Mac mostram um aviso na primeira vez. O `LEIA-ME.txt` explica o que fazer.

**Memória para a IA:** 4 a 8 GB para o modelo leve, 8 GB ou mais para o recomendado.

## Estado

Usado no Windows 11. As versões de Mac e Linux são compiladas, mas a de Mac **ainda não foi testada** num computador real.

## Privacidade

Nada sai do computador, exceto os downloads que você pede. A ficha da família e os outros dados ficam em `dados/`, **sem cifra**: quem tiver o pendrive na mão consegue ler. O acesso pelo Wi-Fi também não é cifrado.

## Compilar

Precisa só do [Go](https://go.dev) 1.22 ou mais novo. Não há dependências externas. Veja `codigo-fonte/COMPILAR.txt`.

```sh
cd codigo-fonte
go test ./...
go build -ldflags="-H windowsgui" -o ../Farol.exe .
```

## Contribuir

Ajuda muito bem-vinda, sobretudo de **profissionais de saúde e bombeiros** para revisar os textos em `guias/`. São arquivos `.md` simples. Ao corrigir uma informação, indique a fonte.

## Licença

[MIT](LICENSE), para o código e os guias.

As bibliotecas, fontes e dados de terceiros incluídos mantêm as próprias licenças, em `sistema/licencas/`. Mapas © colaboradores do [OpenStreetMap](https://www.openstreetmap.org/copyright). Mapa-múndi: Natural Earth.
