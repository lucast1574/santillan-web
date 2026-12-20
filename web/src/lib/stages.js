export const stages = {
  received: 'Recibida',
  review: 'En revisión',
  in_progress: 'En desarrollo',
  completed: 'Entregada',
  closed: 'Cerrada'
};
export const milestones = Object.keys(stages).filter(key => key !== 'closed');
