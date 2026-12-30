export interface CareerProps {
  position: string;
  company: string;
  company_legal_name?: string | null;
  logo: string | null;
  location: string;
  location_type: string;
  type: string;
  start_date: string;
  end_date: string | null;
  industry: string;
  link: string | null;
  responsibilities?: string[];
}

export interface EducationProps {
  school: string;
  major: string;
  logo: string;
  location: string;
  degree: string;
  start_year: number;
  end_year: number | null;
  link: string;
  highlights?: string[];
}
