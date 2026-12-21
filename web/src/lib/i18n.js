import { page } from '$app/state';
import { englishPath, isEnglish } from './paths.js';

export const english = () => isEnglish(page.url.pathname);
export const t = (es, en) => english() ? en : es;
export const link = path => english() ? englishPath(path) : path;
