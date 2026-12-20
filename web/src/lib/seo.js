export const origin = 'https://santillan.pro';
export const home = origin + '/';
export const company = {
  '@type': 'Organization',
  '@id': home + '#santillan',
  name: 'Santillan',
  email: 'lucas@santillan.pro',
  url: home,
  logo: home + 'favicon.svg',
  founder: { '@type': 'Person', name: 'Lucas Santillan', url: 'https://lucas.santillan.pro/' }
};
