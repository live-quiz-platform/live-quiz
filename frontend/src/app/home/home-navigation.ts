import { UserRole } from '../auth/auth.service';
import { HomeIconName } from './home-icon';

export interface HomeSection {
  id: string;
  title: string;
  description: string;
  icon: HomeIconName;
  roles: readonly UserRole[];
  route: string | null;
}

const sections: readonly HomeSection[] = [
  {id:'questions',title:'Question bank',description:'A space for your questions and ideas.',icon:'questions',roles:['professor'],route:'/questions'},
  {id:'quizzes',title:'Quizzes',description:'Bring your best questions into a quiz.',icon:'quizzes',roles:['professor'],route:'/quizzes'},
  {id:'groups',title:'Groups',description:'Your courses and the people you learn with.',icon:'groups',roles:['student','professor'],route:null},
  {id:'session',title:'Live session',description:'Get ready for the next quiz with your class.',icon:'session',roles:['student','professor'],route:null},
  {id:'statistics',title:'Statistics',description:'Your results and progress, all in one place.',icon:'statistics',roles:['student','professor'],route:null},
  {id:'accounts',title:'Manage accounts',description:'Manage the people in your learning community.',icon:'accounts',roles:['administrator'],route:null}
];

export function getHomeSections(role: UserRole): readonly HomeSection[] {
  return sections.filter(section => section.roles.includes(role));
}

export const homeIntro: Record<UserRole, {eyebrow: string; title: string; description: string}> = {
  student: {eyebrow:'YOUR LEARNING SPACE',title:'A little curiosity. A lot to discover.',description:'Your groups, live quizzes and progress. Together in one place.'},
  professor: {eyebrow:'YOUR TEACHING SPACE',title:'Good questions. Great conversations.',description:'Bring your questions, quizzes and classes together.'},
  administrator: {eyebrow:'YOUR PLATFORM SPACE',title:'A place for everyone to learn.',description:'Keep your community connected and organized.'}
};
