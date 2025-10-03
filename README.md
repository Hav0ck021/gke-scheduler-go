# gke-scheduler-go
Projeto de desenvolvimento para ambientes de DevOps, que utilizem a Google Cloud Platform para hospedar seus clusters.
Trata-se de um scaler baseado em requisições HTTP, para diminuir a utilização de recursos em ambientes de estudo e desenvolvimento.
A API lista todos os clusters encontrados em um projeto e realiza ações de salvar os dados de cada cluster e seus workloads, além de poder inicializar ou interrompê-los.


# Todo list

 - [] Fazer a interface para a pasta services
 - [] Criar a lógica da execução da rota /list
 - [] Criar a lógica para coletar dados de apenas um cluster
 - [] Criar a lógica para escalonar apenas um cluster
 - [] Revisar o Dockerfile