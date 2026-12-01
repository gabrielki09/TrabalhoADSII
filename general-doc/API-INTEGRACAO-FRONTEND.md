t# Oriental Systems — Guia de integração da API

Este guia descreve os 21 endpoints registrados no código revisado em 28/11/2026. Inclui os contratos HTTP, as validações e os pontos que afetam a integração. Os IDs, preços e horários dos exemplos são ilustrativos. Os exemplos de sucesso para rotas com falhas conhecidas representam o formato declarado pelo código e estão identificados nas respectivas seções.

## Índice

- [Oriental Systems — Guia de integração da API](#oriental-systems--guia-de-integração-da-api)
  - [Índice](#índice)
  - [Mapa do projeto](#mapa-do-projeto)
  - [Conexão com a API](#conexão-com-a-api)
  - [Convenções HTTP e erros](#convenções-http-e-erros)
  - [Catálogo de endpoints](#catálogo-de-endpoints)
  - [Saúde da API](#saúde-da-api)
  - [Categorias](#categorias)
    - [CategoryInput](#categoryinput)
    - [Comportamento por operação](#comportamento-por-operação)
  - [Produtos](#produtos)
    - [ProductCreateInput](#productcreateinput)
    - [ProductUpdateInput](#productupdateinput)
    - [Comportamento por operação](#comportamento-por-operação-1)
  - [Definições de atributos](#definições-de-atributos)
    - [AttributeDefinitionCreateInput](#attributedefinitioncreateinput)
    - [AttributeDefinitionUpdateInput](#attributedefinitionupdateinput)
    - [Comportamento por operação](#comportamento-por-operação-2)
  - [Carrinho e pagamento simulado](#carrinho-e-pagamento-simulado)
    - [POST /api/shopping-cart](#post-apishopping-cart)
    - [PUT /api/pay/shopping-cart](#put-apipayshopping-cart)
  - [Roteiro de integração](#roteiro-de-integração)
    - [Primeiras chamadas](#primeiras-chamadas)
    - [Casos para conferir](#casos-para-conferir)

## Mapa do projeto

| Local | Responsabilidade |
| --- | --- |
| [api/cmd/server](../api/cmd/server/main.go) | Lê a configuração, conecta ao PostgreSQL e inicia o servidor HTTP. |
| [api/internal/routes](../api/internal/routes/routes.go) | Registra a saúde da API, monta os módulos em `/api` e aplica CORS. |
| [api/internal/modules](../api/internal/modules/) | Rotas, controllers, serviços e repositórios de categorias, produtos, definições de atributos e carrinho. O módulo de pagamento registra o histórico no banco. |
| [api/internal/http](../api/internal/http/) | Estruturas de entrada e resposta JSON, validações e tratamento de erros de leitura. |
| [api/internal/mapper](../api/internal/mapper/) e [api/models](../api/models/) | Dados internos e conversão para os formatos públicos. |
| [api/internal/database](../api/internal/database/) | Pool de conexões e esquema PostgreSQL. |
| [api/cmd/cli](../api/cmd/cli/main.go) | Utilitários de terminal para listar rotas dos módulos e operar o banco. |
| [compose.yaml](../compose.yaml) | Serviços locais do backend e PostgreSQL. |
| [app](../app/) | Pasta reservada para o front, com arquivos de configuração e sem código de interface versionado. |

Uma categoria pode agrupar vários produtos. Uma definição de atributo pertence a uma categoria **ou** a um produto. O valor preenchido fica associado ao produto e à definição. Um carrinho contém itens ligados ao catálogo. A finalização simulada grava um pedido e um registro de pagamento vinculados ao carrinho.

## Conexão com a API

- **URL:** `https://trabalhoadsii-api.vercel.app/api`. A porta HTTP vem de `PORT`. O Compose publica a porta `3100` do contêiner na porta `3100` da máquina. Em outro ambiente, configure a URL base do front conforme o endereço fornecido pelo backend.
- **Autenticação:** as rotas atuais são públicas. O código de rotas não exige token, cookie ou sessão. Não há endpoint de login ou de usuários.
- **CORS:** o navegador precisa usar uma origem permitida, incluindo host e porta. A lista atual está abaixo. O middleware devolve `204` sem corpo para `OPTIONS`. Em origens fora da lista, a resposta não tem `Access-Control-Allow-Origin`, mesmo quando o preflight recebe `204`. Cabeçalhos permitidos no preflight: `Content-Type`, `Accept` e `Authorization`. Métodos anunciados: `GET`, `POST`, `PUT`, `PATCH`, `DELETE` e `OPTIONS`. [Configuração de CORS](../api/internal/routes/cors/cors.go)

```text
http://localhost:5174
http://localhost:9000
http://127.0.0.1:9000
http://localhost:9090
http://127.0.0.1:9090
http://127.0.0.1:5500
http://127.0.0.1:5000
```

## Convenções HTTP e erros

- Envie `Content-Type: application/json` nas rotas com corpo e `Accept: application/json` nas chamadas. Envie números e booleanos como valores JSON, por exemplo `39.9` e `true`.
- Nas rotas com `{id}`, substitua o marcador pelo ID inteiro do recurso. IDs em formato inválido retornam `400`. O parser da URL aceita inteiros zero ou negativos, que seguem para o repositório e recebem o tratamento específico da rota.
- Os nomes em JSON usam `snake_case`. Os controllers rejeitam campos desconhecidos no objeto e nos itens dos arrays.
- Datas são strings RFC 3339, como `"2026-11-28T15:00:00Z"`. O campo `deleted_at` é anulável no catálogo. No carrinho e nos itens, ele é omitido quando nulo.
- Preço, valores e quantidades são números JSON. Os campos tabulares correspondentes usam `NUMERIC(12, 2)` no banco. O backend usa `float64` para os cálculos do carrinho. Formate os números na interface e use o `total` retornado quando a operação de criação estiver disponível.
- As listagens retornam arrays em `data`, inclusive `[]` sem resultados. Elas trazem registros ativos e não garantem ordem. Nenhuma rota usa paginação, busca, parâmetro de ordenação ou expansão de relacionamentos. O parser `filterV1` existe no código, mas não está ligado aos handlers atuais.

Sucesso com recurso.

```json
{
  "message": "Categoria cadastrada com sucesso!",
  "success": true,
  "data": {
    "category": {
      "id": 2,
      "name": "Bebidas",
      "created_at": "2026-11-28T15:00:00Z",
      "updated_at": "2026-11-28T15:00:00Z",
      "deleted_at": null
    }
  }
}
```

Erro de validação `422`. O campo `error` mapeia nomes dos campos para arrays de mensagens. Índices de arrays começam em zero.

```json
{
  "message": "Erro de validação.",
  "success": false,
  "error": {
    "items.0.amount": ["A quantidade deve ser maior que zero."]
  }
}
```

Erro de leitura `400`. A forma de `error` pode usar `message`, `fields` ou `details`. Por exemplo, um corpo vazio produz o objeto abaixo.

```json
{
  "message": "Erro ao ler os dados.",
  "success": false,
  "error": {
    "message": "Payload vazio."
  }
}
```

| Código | Como aparece no projeto |
| --- | --- |
| `200 OK` | Listagem, detalhe, alteração de catálogo, desativação, reativação e saúde. |
| `201 Created` | Criação de recurso e sucesso declarado do pagamento simulado. |
| `204 No Content` | Preflight `OPTIONS`, sem corpo. |
| `400 Bad Request` | Falha ao ler JSON ou ID, regra de negócio do pagamento e erros de persistência. A maioria dos erros de serviço usa `error: { "error": "<detalhe>" }`. |
| `404 Not Found` | Detalhe de categoria, produto ou definição ausente. Também em alguns casos na edição de produto. O controller usa `error: {}`. |
| `422 Unprocessable Entity` | Campos ou referências inválidos quando o serviço reporta erro de validação. |
| `404` / `405` do roteador | Caminho sem registro ou método incompatível. Essas respostas podem vir como texto, fora do envelope JSON. `HEAD` é aceito implicitamente nas rotas `GET` pelo roteador Go, sem corpo na resposta HTTP. |

Para preencher erros de formulário, trate primeiro o formato de `422`. Nos demais casos, use `message` como mensagem geral e deixe o detalhe técnico para diagnóstico. Use também o status HTTP e o tipo de conteúdo para lidar com respostas fora do envelope. [Envelope JSON](../api/internal/helpers/response/response.go) · [Erros de leitura](../api/internal/http/httpx/httpx.go)

## Catálogo de endpoints

Os caminhos abaixo já incluem `/api`. Os retornos indicam o conteúdo de `data` dentro do envelope.

| Método | Rota | Corpo | Sucesso | `data` |
| --- | --- | --- | --- | --- |
| GET | `/api/health` | — | `200` | `{}` |
| GET | `/api/categories` | — | `200` | `Category[]` |
| GET | `/api/categories/{id}` | — | `200` | `{ category }` |
| POST | `/api/categories` | `CategoryInput` | `201` | `{ category }` |
| PUT | `/api/categories/{id}` | `CategoryInput` | `200`¹ | `{ category }` |
| DELETE | `/api/categories/delete/{id}` | — | `200` | `{}` |
| PATCH | `/api/categories/active/{id}` | — | `200` | `{}` |
| GET | `/api/products` | — | `200` | `Product[]` |
| GET | `/api/products/{id}` | — | `200` | `{ product }` |
| POST | `/api/products` | `ProductCreateInput` | `201` | `{ product }` |
| PUT | `/api/products/{id}` | `ProductUpdateInput` | `200` | `{ product }` |
| DELETE | `/api/products/delete/{id}` | — | `200` | `{}` |
| PATCH | `/api/products/active/{id}` | — | `200` | `{}` |
| GET | `/api/attribute-definitions` | — | `200` | `AttributeDefinition[]` |
| GET | `/api/attribute-definitions/{id}` | — | `200` | `{ attribute_definition }` |
| POST | `/api/attribute-definitions` | `AttributeDefinitionCreateInput` | `201` | `{ attribute_definition }` |
| PUT | `/api/attribute-definitions/{id}` | `AttributeDefinitionUpdateInput` | `200` | `{ attribute_definition }` |
| DELETE | `/api/attribute-definitions/delete/{id}` | — | `200` | `{}` |
| PATCH | `/api/attribute-definitions/active/{id}` | — | `200` | `{}` |
| POST | `/api/shopping-cart` | `ShoppingCartCreateInput` | `201`¹ | `{ shopping_cart }` |
| PUT | `/api/pay/shopping-cart` | `ShoppingCartPaymentInput` | `201`¹ | `{ shopping_cart }` |

¹ Status declarado pelo controller. Veja os bloqueios nas seções da rota antes de integrar o caminho de sucesso.

## Saúde da API

`GET /api/health` dispensa corpo, parâmetros e autenticação. Retorna `200` com o JSON abaixo. O handler indica que o servidor HTTP respondeu. Ele não executa uma nova consulta ao banco a cada chamada.

```json
{
  "message": "Api on",
  "success": true,
  "data": {}
}
```

## Categorias

`Category` tem `id` inteiro, `name` string, `created_at` e `updated_at` como datas, e `deleted_at` como data ou `null`. O exemplo completo está em [Convenções HTTP e erros](#convenções-http-e-erros).

### CategoryInput

Usado em `POST /api/categories` e `PUT /api/categories/{id}`. O campo `name` é obrigatório, deve ter conteúdo após ignorar espaços nas pontas e pode ter até 100 caracteres na validação. O código salva o valor original recebido.

```json
{
  "name": "Bebidas"
}
```

### Comportamento por operação

| Operação | Comportamento e erros |
| --- | --- |
| Listar | `200` com `data: Category[]`. Exclui categorias desativadas. Erro de consulta dá `400`. |
| Detalhar | `200` com `data.category`. Busca também categorias desativadas e preenche `deleted_at` nesse caso. ID inexistente dá `404`. |
| Criar | `201` com `data.category`. Nome ausente ou inválido dá `422`. O esquema permite categorias com o mesmo nome. |
| Editar | Contrato do controller: `200` com `data.category`, ou `422` por nome inválido. **Bloqueio atual:** o `UPDATE` tem uma vírgula após `name = $2`, antes do `WHERE`. Um payload válido chega ao banco e a operação responde `400`. |
| Desativar | `200` com `data: {}`. Preenche `deleted_at` e atualiza `updated_at`; os produtos vinculados permanecem como estavam. Pode retornar `200` mesmo sem encontrar o ID, pois o repositório ignora a contagem de linhas. |
| Reativar | `200` com `data: {}`. Limpa `deleted_at` e atualiza `updated_at`. Também pode retornar `200` sem encontrar o ID. |

Nas ações sem corpo, ID inválido ou falha no banco gera `400`. [Rotas](../api/internal/modules/categories/routes/category_route.go) · [Repositório](../api/internal/modules/categories/repository/category_repository.go)

## Produtos

As listagens retornam `Product[]` diretamente em `data`. O detalhe, a criação e a edição retornam `data.product`. A estrutura tem este formato.

```json
{
  "id": 18,
  "category_id": 2,
  "name": "Chá verde",
  "price": 39.9,
  "amount": 12,
  "created_at": "2026-11-28T15:05:00Z",
  "updated_at": "2026-11-28T15:05:00Z",
  "deleted_at": null
}
```

`id` e `category_id` são inteiros. `name` é string. `price` é o preço unitário do catálogo e `amount` é a quantidade de estoque. A resposta não inclui a categoria expandida ou os valores de `attributes`. As definições podem ser lidas pelo endpoint próprio. O código grava os valores enviados na tabela `product_attribute_values`, que hoje não tem endpoint de leitura.

### ProductCreateInput

`POST /api/products` cria o produto e seus valores de atributos em uma transação.

| Campo | Tipo | Regra |
| --- | --- | --- |
| `category_id` | inteiro | Obrigatório, maior que zero. A categoria deve existir e estar ativa. |
| `name` | string | Obrigatório, de 1 a 100 caracteres depois de ignorar espaços nas pontas para validar. |
| `price` | número | Obrigatório, finito e maior que zero. |
| `amount` | número | Obrigatório, finito e maior que zero. Aceita valor fracionário. |
| `attributes` | array | Opcional. Omitido, `null` ou `[]` cria o produto sem gravar valores de atributos. |
| `attributes[].attribute_definition_id` | inteiro | Obrigatório por item, positivo e sem repetir na mesma lista. A definição deve estar ativa e pertencer à categoria ou ao produto correspondente. |
| `attributes[].value` | string, número ou booleano | Obrigatório quando o item é enviado. O tipo deve corresponder ao `data_type` da definição. `null` é inválido. |

Para informar atributos já na criação, use definições da categoria criada previamente. Para atributos exclusivos do novo produto, crie primeiro o produto, depois as definições vinculadas ao ID dele e, por fim, envie os valores na edição.

```json
{
  "category_id": 2,
  "name": "Chá verde",
  "price": 39.9,
  "amount": 12,
  "attributes": [
    { "attribute_definition_id": 6, "value": "Japão" }
  ]
}
```

### ProductUpdateInput

`PUT /api/products/{id}` tem comportamento de edição parcial. `category_id`, `name`, `price` e `amount` são opcionais, com as mesmas regras da criação quando enviados com valor. Omitir ou enviar `null` preserva o valor salvo. `{}` é aceito e ainda atualiza `updated_at`. Para zerar estoque, a edição atual rejeita `amount: 0`.

`attributes` também é opcional. Omitir, usar `null` ou enviar `[]` preserva os valores existentes. Cada item altera somente a definição indicada. O array não substitui a coleção inteira.

| Campos no item | Efeito |
| --- | --- |
| `attribute_definition_id` + `value`, com `delete` ausente ou `false` | Insere, atualiza ou restaura o valor da definição para esse produto. |
| `attribute_definition_id` + `delete: true` | Desativa o valor existente. `value` pode ser omitido. Se o valor não estiver ativo ou não existir, toda a edição falha com `404`. |

A definição precisa estar ativa e pertencer ao produto ou à categoria que o produto terá após a edição. A mudança de categoria não remove automaticamente os valores gravados para a categoria anterior. Se precisar limpar esses valores via API, remova-os antes de trocar a categoria.

```json
{
  "price": 42.5,
  "attributes": [
    { "attribute_definition_id": 6, "value": "Brasil" },
    { "attribute_definition_id": 8, "delete": true }
  ]
}
```

### Comportamento por operação

| Operação | Comportamento e erros |
| --- | --- |
| Listar | `200` com `Product[]` de produtos ativos. Categoria desativada não exclui seus produtos da listagem. Erro de consulta dá `400`. |
| Detalhar | `200` com `data.product` para produto ativo. Produto inexistente ou desativado dá `404`. |
| Criar | `201` com `data.product`. Campos inválidos, categoria inexistente/inativa ou erro de associação/tipo de atributo dão `422`. |
| Editar | `200` com `data.product`. As mesmas validações de referência e tipo podem gerar `422`. Produto inexistente/desativado ou tentativa de remover valor ausente dá `404`. |
| Desativar | `200` com `data: {}`. Preenche `deleted_at` e atualiza `updated_at`. A operação pode dar `200` para ID inexistente. |
| Reativar | `200` com `data: {}`. Limpa `deleted_at` e atualiza `updated_at`. A operação pode dar `200` para ID inexistente. |

Na criação e na edição, um erro ao gravar qualquer valor de atributo desfaz a operação inteira. Erros de validação de estrutura usam chaves como `attributes.0.value`. Validações da definição no banco podem retornar as chaves `attribute_definition_id` ou `value` sem o índice. [Rotas](../api/internal/modules/products/routes/product_route.go) · [Validação](../api/internal/http/request/products/product_request.go) · [Serviço](../api/internal/modules/products/services/product_service.go)

## Definições de atributos

Uma definição descreve um campo que pode ser preenchido para um produto. O preenchimento do valor acontece nos endpoints de [Produtos](#produtos). As listagens retornam `AttributeDefinition[]` diretamente em `data`. O detalhe, a criação e a edição retornam `data.attribute_definition`.

```json
{
  "id": 6,
  "category_id": 2,
  "product_id": null,
  "name": "Origem",
  "key": "origem",
  "data_type": "text",
  "created_at": "2026-11-28T15:02:00Z",
  "updated_at": "2026-11-28T15:02:00Z",
  "deleted_at": null
}
```

`id` é inteiro. `category_id` e `product_id` são inteiros ou `null`. `name`, `key` e `data_type` são strings. O exemplo acima representa criação ou listagem. **No GET de detalhe, `category_id` vem `null` até para uma definição vinculada a uma categoria**, pois o SQL do detalhe não seleciona essa coluna. Para identificar o vínculo no front, use os dados da listagem.

### AttributeDefinitionCreateInput

| Campo | Tipo | Regra |
| --- | --- | --- |
| `category_id` | inteiro ou `null` | Positivo se informado. Vínculo com uma categoria existente. |
| `product_id` | inteiro ou `null` | Positivo se informado. Vínculo com um produto existente. |
| `name` | string | Obrigatório e com até 255 caracteres após ignorar espaços nas pontas na validação. |
| `key` | string | Obrigatório e com até 100 caracteres após ignorar espaços nas pontas. O código não aplica um padrão de slug. |
| `data_type` | string | Obrigatório. Um de `text`, `number`, `boolean` ou `select`. Valores diferenciam maiúsculas de minúsculas. |

Informe exatamente um vínculo. O outro pode ser omitido ou `null`. Enviar os dois ou deixar ambos ausentes gera `422` com a chave `scope`. O banco verifica a existência do vínculo. Na criação da definição, o serviço não exige que a categoria ou o produto de referência esteja ativo.

```json
{
  "category_id": 2,
  "name": "Origem",
  "key": "origem",
  "data_type": "text"
}
```

Para uma definição exclusiva de produto, use, por exemplo, `{"product_id":18,"name":"Importado","key":"importado","data_type":"boolean"}`.

| `data_type` | `attributes[].value` na escrita de produto | Exemplo |
| --- | --- | --- |
| `text` | String JSON | `"Japão"` |
| `number` | Número JSON | `250` |
| `boolean` | Booleano JSON | `true` |
| `select` | String JSON | `"premium"` |

Para `select`, a API valida o tipo string. A definição não expõe campo para cadastrar ou consultar opções. O banco exige `key` única entre as definições **ativas vinculadas a categorias**, inclusive quando são de categorias diferentes. Para definições **ativas vinculadas a produtos**, a unicidade é por par `(product_id, key)`. Uma chave duplicada pode causar `400` na criação, edição ou reativação.

### AttributeDefinitionUpdateInput

`PUT /api/attribute-definitions/{id}` aceita somente `name` e `key`. Cada campo é opcional. Omitir ou enviar `null` preserva o valor. `{}` é aceito e atualiza `updated_at`. Enviar `category_id`, `product_id` ou `data_type` dá `400` por campo desconhecido.

```json
{
  "name": "País de origem",
  "key": "pais_origem"
}
```

### Comportamento por operação

| Operação | Comportamento e erros |
| --- | --- |
| Listar | `200` com `AttributeDefinition[]` de definições ativas. Inclui os campos de vínculo. Erro de consulta dá `400`. |
| Detalhar | `200` com `data.attribute_definition`. A consulta do detalhe omite `category_id`. Ausente ou desativada dá `404`. |
| Criar | `201` com `data.attribute_definition`. Escopo, campo, tipo ou referência inválida dá `422`. Conflitos de chave dão `400`. |
| Editar | `200` com `data.attribute_definition`. Nome ou chave inválidos dão `422`. ID inexistente, definição desativada ou conflito de chave dão `400`. |
| Desativar | `200` com `data: {}`. Preenche `deleted_at`. ID inexistente ou definição já desativada dá `400`. Os valores de produto existentes não são apagados. |
| Reativar | `200` com `data: {}`. Limpa `deleted_at`. ID inexistente, definição já ativa ou conflito de chave dá `400`. |

[Rotas](../api/internal/modules/attribute_definitions/routes/attribute_definition_route.go) · [Validação](../api/internal/http/request/attribute_definitions/attribute_definition_request.go) · [Repositório](../api/internal/modules/attribute_definitions/repository/attribute_definition_repository.go)

## Carrinho e pagamento simulado

O fluxo previsto é montar os itens no front, enviar a seleção completa em `POST /api/shopping-cart` e guardar o ID retornado para `PUT /api/pay/shopping-cart`. As duas rotas estão registradas e possuem bloqueios no caminho de sucesso descritos abaixo.

Não há endpoints para listar, buscar, editar ou cancelar carrinhos, nem para listar pedidos, histórico ou formas de pagamento. O front precisa manter o rascunho local enquanto o usuário adiciona itens, altera quantidades ou remove produtos. O pagamento usa um ID de forma de pagamento já cadastrado no banco do ambiente.

### POST /api/shopping-cart

Cria um carrinho novo a cada requisição válida que conclui a transação. O status inicial previsto é `pending`. A requisição recebe um objeto `ShoppingCartCreateInput`.

| Campo | Tipo | Regra |
| --- | --- | --- |
| `user_id` | inteiro ou `null` | Opcional. Se informado, deve ser positivo. A FK atual aponta para `products.id`, e não existe rota de usuários. Para o fluxo simples, omita o campo ou use `null`. |
| `freight` | número | Frete geral, opcional. Padrão `0`, finito e não negativo. |
| `discount` | número | Desconto geral, opcional. Padrão `0`, finito e não negativo. |
| `items` | array | Obrigatório, com pelo menos uma entrada. Envie produtos distintos, agrupando a quantidade de cada produto em uma única linha. |
| `items[].product_id` | inteiro | Obrigatório, positivo e existente no catálogo por FK. A criação não verifica produto ativo ou estoque disponível. |
| `items[].price` | número | Obrigatório para um item normal, finito e maior que zero. O preço é lido do payload e não comparado ao preço cadastrado. |
| `items[].amount` | número | Obrigatório para um item normal, finito e maior que zero. Aceita valor fracionário. |
| `items[].freight` | número | Frete da linha, opcional. Padrão `0`, finito e não negativo. |
| `items[].discount` | número | Desconto da linha, opcional. Padrão `0`, finito e não negativo. |
| `items[].shopping_cart_id` | inteiro | Aceito pelo DTO, porém substituído pelo ID gerado. Omita na criação. Se enviado, não pode ser negativo. |
| `items[].delete` | booleano | Aceito pelo DTO. Quando `true`, a entrada pula as validações de preço, quantidade, frete e desconto e tenta remover uma linha do carrinho que acabou de ser criado. Omita e envie somente os produtos selecionados. Um array composto só por entradas com `delete: true` passa na validação de tamanho e pode resultar num carrinho sem itens quando a persistência funcionar. |

`sub_total`, `total` e `status` são campos da resposta. Se enviados no corpo, são rejeitados como campos desconhecidos. Valorize o frete e o desconto no nível do item ou do carrinho conforme o caso, já que o cálculo considera ambos.

```json
{
  "freight": 10,
  "discount": 5,
  "items": [
    {
      "product_id": 18,
      "price": 39.9,
      "amount": 2,
      "freight": 5,
      "discount": 2
    }
  ]
}
```

| Campo calculado | Regra | Exemplo acima |
| --- | --- | --- |
| `items[].sub_total` | `amount × price` | 79,80 |
| `items[].total` | Subtotal do item + frete do item − desconto do item | 82,80 |
| `sub_total` | Soma dos subtotais gravados dos itens | 79,80 |
| `total` | Soma dos totais gravados dos itens + frete do carrinho − desconto do carrinho | 87,80 |

Um desconto que deixa o total da linha negativo gera `422` com a chave `items`. Um desconto geral que deixa o total final negativo gera `422` com a chave `discount`. Zero é permitido pela regra de total. Campos com erro em uma linha aparecem em chaves como `items.0.product_id`. Erro de FK durante o cadastro retorna `400` se alcançado antes do bloqueio abaixo.

**Bloqueio atual.** A consulta de `UpdateTotals` usa `i.shopping_cart_id` no `JOIN`, mas o CTE dos itens não devolve a coluna. Além disso, o `Scan` tem seis destinos para dez colunas e o método devolve um carrinho zerado ao final. O serviço acessa `*shoppingCart.Items` antes de tratar o erro. Um cadastro válido que chega nessa etapa pode encerrar a requisição sem o envelope JSON e provocar rollback.

O contrato de sucesso declarado é `201` com `data.shopping_cart`. Exemplo do formato esperado após a correção do caminho de sucesso.

```json
{
  "message": "Carrinho de compras cadastrada com sucesso!",
  "success": true,
  "data": {
    "shopping_cart": {
      "id": 42,
      "user_id": null,
      "freight": 10,
      "discount": 5,
      "sub_total": 79.8,
      "total": 87.8,
      "status": "pending",
      "created_at": "2026-11-28T15:10:00Z",
      "updated_at": "2026-11-28T15:10:00Z",
      "items": [
        {
          "id": 92,
          "shopping_cart_id": 42,
          "product_id": 18,
          "price": 39.9,
          "amount": 2,
          "freight": 5,
          "discount": 2,
          "sub_total": 79.8,
          "total": 82.8,
          "status": "pending",
          "created_at": "2026-11-28T15:10:00Z",
          "updated_at": "2026-11-28T15:10:00Z"
        }
      ]
    }
  }
}
```

IDs são inteiros. `user_id` vem como inteiro ou `null`. Frete, desconto, preço, subtotal, total e quantidade são números. `status` é `pending` ou `paid`. `created_at` e `updated_at` são strings de data. `deleted_at` é uma string de data quando presente e é omitido quando nulo. `items` é omitido se a lista estiver vazia.

Na correção do backend, confira também a leitura dos itens. A consulta agrega chaves como `product_id` e `shopping_cart_id` em JSON, mas o modelo Go não mapeia os nomes com sublinhado. Esses campos precisam ser preenchidos para a resposta e para a baixa de estoque funcionar com o produto correto. [Modelo do item](../api/models/shopping_cart/shopping_cart_item_model.go)

### PUT /api/pay/shopping-cart

Registra um pagamento simulado para um carrinho existente. O ID vai no JSON. A URL registrada termina em `/shopping-cart`, sem segmento adicional. O corpo segue `ShoppingCartPaymentInput`.

| Campo | Tipo | Regra |
| --- | --- | --- |
| `shopping_cart_id` | inteiro | Obrigatório, maior que zero. Use `data.shopping_cart.id` da criação. |
| `payment_form_id` | inteiro | Obrigatório, maior que zero. Precisa existir em `payment_forms`. Não presuma IDs iguais entre ambientes. |
| `amount` | número | Valor entregue ou registrado como pago. Deve ser finito, não negativo e igual ou superior ao total do carrinho. Omitido ou `null` vira `0` no DTO. Envie explicitamente. |

```json
{
  "shopping_cart_id": 42,
  "payment_form_id": 1,
  "amount": 87.8
}
```

No fluxo previsto, o serviço bloqueia o registro do carrinho para a transação, verifica se já foi pago e se o valor é suficiente, baixa o estoque, cria o pedido, registra o pagamento e marca carrinho e itens como `paid`. O código aceita valor maior que o total e grava o valor informado integralmente. O retorno não contém troco, ID do pedido, histórico ou dados de uma transação externa.

O controller declara `201` com `data.shopping_cart`. O formato é o mesmo da criação, com `status: "paid"` no carrinho e nos itens após o pagamento. Um ID não positivo ou um valor negativo dá `422`. Carrinho inexistente, cancelado, já pago, valor insuficiente ou forma de pagamento inexistente entram na categoria de erro `400` quando as respectivas verificações são alcançadas. A verificação de cancelamento existe no serviço, mas a consulta atual não lê `deleted_at`.

**Bloqueio atual.** Para um carrinho existente, `FindForUpdate` devolve dez colunas para seis destinos de `Scan`. Isso impede que um pagamento válido avance e o controller devolve `400`. Mesmo após alinhar essa leitura, a variável local sombreia o carrinho usado na montagem da resposta e o repositório de pagamento do carrinho devolve um modelo vazio. Nessa condição, o acesso aos itens pode causar uma falha na resposta **depois** de efetivar a transação. Evite reenvio automático após uma falha de conexão.

A baixa de estoque atual permite saldo negativo e pode alcançar produtos desativados. O front pode exibir a quantidade disponível do catálogo como referência. A garantia de estoque precisa vir do backend. O esquema tenta cadastrar `Dinheiro`, `PIX` e `Cartão`, mas a carga inicial tem a falha descrita em [Conexão com a API](#conexão-com-a-api). Use os IDs reais fornecidos para o banco de integração.

[Rotas](../api/internal/modules/shopping_cart/routes/shopping_cart_route.go) · [Serviço](../api/internal/modules/shopping_cart/services/shopping_cart_service.go) · [Repositório](../api/internal/modules/shopping_cart/repository/shopping_cart_repository.go) · [Registro de pagamento](../api/internal/modules/payment_shopping_cart/repository/payment_shopping_cart_repository.go)

## Roteiro de integração

### Primeiras chamadas

Com o ambiente carregado, execute o exemplo abaixo a partir do terminal. O ID da categoria criada fica em `data.category.id`.

```bash
API_BASE='https://trabalhoadsii-api.vercel.app/api'

curl -i "$API_BASE/health"

curl -i "$API_BASE/categories" \
  -H 'Accept: application/json'

curl -i -X POST "$API_BASE/categories" \
  -H 'Accept: application/json' \
  -H 'Content-Type: application/json' \
  --data '{"name":"Bebidas"}'
```

Depois, use o ID real da categoria para criar uma definição e um produto de teste. Para um fluxo de produto com atributo, crie a definição antes e passe seu ID em `attributes`. Para montar a tela, consulte as listagens e relacione os recursos pelos IDs. Mantenha os itens do carrinho no estado local da interface até enviar o corpo completo.

### Casos para conferir

| Cenário | Resultado conforme o código |
| --- | --- |
| Saúde da API disponível | `200`, `success: true`, `data: {}`. |
| Listagem sem registros ativos | `200`, `data: []`. |
| Criação de categoria com nome vazio | `422`, com mensagens em `error.name`. |
| Edição de categoria com nome válido | `400` enquanto o SQL atual tiver a vírgula inválida. |
| Produto com categoria inexistente ou desativada | `422`, com mensagens em `error.category_id`. |
| Produto com campo desconhecido no JSON | `400`, com identificação do campo em `error.fields`. |
| Produto desativado consultado por ID | `404` em JSON. Depois de reativar, volta a aparecer nas leituras. |
| Definição com os dois vínculos preenchidos | `422`, com mensagens em `error.scope`. |
| Detalhe de uma definição vinculada a categoria | `200`, atualmente com `category_id: null`. |
| Carrinho com `items: []` | `422`, com mensagens em `error.items`. |
| Carrinho com produto repetido | `422`, com erro na chave do `product_id` repetido. |
| Criação de carrinho com dados válidos | A gravação e a resposta estão bloqueadas no caminho de atualização de totais. |
| Pagamento com ID de forma igual a zero | `422`, com mensagens em `error.payment_form_id`. |
| Pagamento para um carrinho existente com dados válidos | `400` pela leitura atual do carrinho. |
| Preflight de uma origem autorizada | `204`, com `Access-Control-Allow-Origin` correspondente. |

