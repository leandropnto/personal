## Lista de features para implementação

1. [] - Implementar o envio de mensagens entre os usuários do sistema. A tela deve mostrar o usuário logado (ex. Treinador), e a lista dos usuários para seleção de qual usuário eu quero falar. Para o treinador, deve mostrar os usuários que já agendaram treinamento alguma vez com o treinador. Para o usuário de Apoio, deve mostrar os treinadores que tem apoio, e para o admin, deve mostrar todos os usuários. A tela de mensagem deve mostrar uma lista das mensagens enviadas e permitir apagar e editar mensagens recentes (dentro de 5min). Adicione no menu uma opção de mensagens e coloque um badge com a quantidade de mensagens não lidas.
2. [] - Crie a funcionalidade de edição de perfil. Deve mostrar uma tela para que o usuário edite os seus dados, envie um avatar (semelhante ao que temos para o treinador)
3. [] - Dentro da agenda, criamos serviços e a cada agenda precisamos digitar o serviço novamente. A ideia é criar um modelo de serviço em que possamos digitar o nome, descrição (talvez um markdown?), subir fotos do treino e ter depoimentos também. Ai ao criar a agenda, listaria os serviços já cadastrados. A ideia é que o aluno possa ver detalhes do treino antes de fazer um agendamento.
4. [] - Criar uma área de depoimentos. Um aluno logado porque adicionar um depoimento e subir uma foto. O depoimento deve ficar pendente até que o treinador aprove a sua publicação. O Aluno so pode criar depoimentos para treinadores com quem ele já tenha feito pelo menos um treinamento. O formulário de depoimento deve ter a seleção dos treinadores, o campo para a descrição e um para upload de uma foto.


De preferência a implementação usando clean arch. Use casos de uso (no laravel seriam actions?)
Após concluir a implementação e realizar os testes, marque a tarefa como concluída.
