import axios from 'axios';

import type { ContactFormData } from './contact-schema';

export const sendContactForm = (formData: ContactFormData) =>
  axios.post<unknown>('/api/contact', { formData });
