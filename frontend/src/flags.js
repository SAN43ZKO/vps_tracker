const COUNTRY_CODES = {
  // Россия и СНГ
  'россия': 'ru', 'рф': 'ru', 'russia': 'ru', 'ru': 'ru',
  'казахстан': 'kz', 'kazakhstan': 'kz', 'kz': 'kz',
  'беларусь': 'by', 'белоруссия': 'by', 'belarus': 'by', 'by': 'by',
  'украина': 'ua', 'ukraine': 'ua', 'ua': 'ua',
  'армения': 'am', 'armenia': 'am', 'am': 'am',
  'грузия': 'ge', 'georgia': 'ge', 'ge': 'ge',
  'узбекистан': 'uz', 'uzbekistan': 'uz', 'uz': 'uz',

  // Европа
  'германия': 'de', 'germany': 'de', 'de': 'de',
  'нидерланды': 'nl', 'голландия': 'nl', 'netherlands': 'nl', 'nl': 'nl',
  'финляндия': 'fi', 'finland': 'fi', 'fi': 'fi',
  'франция': 'fr', 'france': 'fr', 'fr': 'fr',
  'великобритания': 'gb', 'англия': 'gb', 'британия': 'gb', 'uk': 'gb', 'gb': 'gb',
  'польша': 'pl', 'poland': 'pl', 'pl': 'pl',
  'эстония': 'ee', 'estonia': 'ee', 'ee': 'ee',
  'латвия': 'lv', 'latvia': 'lv', 'lv': 'lv',
  'литва': 'lt', 'lithuania': 'lt', 'lt': 'lt',
  'швеция': 'se', 'sweden': 'se', 'se': 'se',
  'швейцария': 'ch', 'switzerland': 'ch', 'ch': 'ch',
  'австрия': 'at', 'austria': 'at', 'at': 'at',
  'чехия': 'cz', 'czech': 'cz', 'cz': 'cz',
  'испания': 'es', 'spain': 'es', 'es': 'es',
  'италия': 'it', 'italy': 'it', 'it': 'it',
  'норвегия': 'no', 'norway': 'no', 'no': 'no',
  'дания': 'dk', 'denmark': 'dk', 'dk': 'dk',
  'ирландия': 'ie', 'ireland': 'ie', 'ie': 'ie',
  'молдова': 'md', 'молдавия': 'md', 'moldova': 'md', 'md': 'md',
  'румыния': 'ro', 'romania': 'ro', 'ro': 'ro',
  'болгария': 'bg', 'bulgaria': 'bg', 'bg': 'bg',
  'сербия': 'rs', 'serbia': 'rs', 'rs': 'rs',

  // Америка и Азия
  'сша': 'us', 'америка': 'us', 'usa': 'us', 'united states': 'us', 'us': 'us',
  'канада': 'ca', 'canada': 'ca', 'ca': 'ca',
  'бразилия': 'br', 'brazil': 'br', 'br': 'br',
  'турция': 'tr', 'turkey': 'tr', 'tr': 'tr',
  'оаэ': 'ae', 'эмираты': 'ae', 'uae': 'ae', 'ae': 'ae',
  'израиль': 'il', 'israel': 'il', 'il': 'il',
  'сингапур': 'sg', 'singapore': 'sg', 'sg': 'sg',
  'япония': 'jp', 'japan': 'jp', 'jp': 'jp',
  'южная корея': 'kr', 'корея': 'kr', 'korea': 'kr', 'kr': 'kr',
  'гонконг': 'hk', 'hong kong': 'hk', 'hk': 'hk',
  'индия': 'in', 'india': 'in', 'in': 'in',
  'австралия': 'au', 'australia': 'au', 'au': 'au'
}

export function getFlagUrl(countryName) {
  if (!countryName) return null
  const key = countryName.trim().toLowerCase()
  const code = COUNTRY_CODES[key] || (key.length === 2 ? key : null)
  return code ? `https://flagcdn.com/${code}.svg` : null
}
