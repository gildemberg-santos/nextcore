export const CONSENT_BANNER = {
  label: 'Aviso de cookies',
  text: 'Usamos cookies de medição (Google Analytics) para entender como o site é usado. Eles só são ativados se você aceitar.',
  policyLink: 'Ler o aviso de privacidade',
  accept: 'Aceitar',
  decline: 'Recusar',
}

export const PRIVACY_PAGE = {
  hero: {
    eyebrow: 'Privacidade',
    title: 'Aviso de privacidade',
    intro:
      'Como a NextCore trata dados pessoais neste site e na gestão dos seus clientes, conforme a Lei Geral de Proteção de Dados (Lei nº 13.709/2018).',
  },
  updatedAt: 'Atualizado em 2 de janeiro de 2027.',
  preferences: 'Rever minha escolha de cookies',
  contactTitle: 'Como falar com a gente',
  contactIntro:
    'A NextCore é a responsável por estes dados. Para tirar dúvidas ou exercer seus direitos, use um destes canais:',
}

export type PrivacySection = { title: string; paragraphs?: string[]; items?: string[] }

export const PRIVACY_SECTIONS: PrivacySection[] = [
  {
    title: 'Cookies e medição de acesso',
    paragraphs: [
      'Se você aceitar, carregamos o Google Tag Manager e o Google Analytics, que usam cookies (como _ga) para registrar as páginas visitadas, cliques e rolagem, o tipo de aparelho e navegador e a localização aproximada. A base legal é o seu consentimento.',
      'Se você recusar, nada disso é carregado e o site funciona normalmente. Você pode mudar a escolha quando quiser; ao retirar o consentimento, apagamos os cookies de medição deste site.',
      'A sua escolha fica guardada no próprio navegador (armazenamento local), para não perguntarmos de novo.',
    ],
  },
  {
    title: 'Quando você entra em contato',
    paragraphs: [
      'O formulário de contato apenas monta uma mensagem no seu aplicativo de e-mail; o site não grava o que você digita. Se você nos escrever por e-mail, WhatsApp ou LinkedIn, usamos os dados que enviar para responder e preparar propostas, e esses serviços também os tratam segundo as próprias políticas.',
    ],
  },
  {
    title: 'Dados de clientes',
    paragraphs: [
      'Para prestar o serviço, registramos em uma área restrita: nome, empresa, e-mail, telefone, CPF ou CNPJ e observações; compras, assinaturas, períodos de demonstração, cobranças e pagamentos; e, no programa de parceria, quem indicou quem.',
      'As bases legais são a execução do contrato, o cumprimento de obrigações legais e fiscais e o nosso legítimo interesse em administrar o negócio e o programa de parceria.',
    ],
  },
  {
    title: 'Registros técnicos e área restrita',
    paragraphs: [
      'Os servidores registram dados técnicos das requisições, como endereço IP, data e página acessada, para segurança e funcionamento. A área restrita usa um cookie de sessão, necessário para manter o acesso de quem a administra.',
    ],
  },
  {
    title: 'Com quem compartilhamos',
    paragraphs: ['Não vendemos dados. Usamos fornecedores que os tratam em nosso nome:'],
    items: [
      'Render, que hospeda o site e a aplicação',
      'MongoDB Atlas, que armazena o banco de dados',
      'Google, para a medição de acesso, somente com o seu consentimento',
    ],
  },
  {
    title: 'Transferência internacional e prazo',
    paragraphs: [
      'Esses fornecedores podem processar dados fora do Brasil, inclusive nos Estados Unidos.',
      'Guardamos os dados enquanto forem necessários para as finalidades acima ou exigidos por lei, e depois os apagamos ou anonimizamos.',
    ],
  },
  {
    title: 'Seus direitos',
    paragraphs: ['A LGPD permite que você peça, a qualquer momento:'],
    items: [
      'Confirmação de que tratamos seus dados e acesso a eles',
      'Correção de dados incompletos, inexatos ou desatualizados',
      'Anonimização, bloqueio ou eliminação de dados desnecessários ou em desacordo com a lei',
      'Portabilidade e informação sobre com quem os compartilhamos',
      'Revogação do consentimento e eliminação dos dados tratados com base nele',
      'Reclamação à Autoridade Nacional de Proteção de Dados (ANPD)',
    ],
  },
]
