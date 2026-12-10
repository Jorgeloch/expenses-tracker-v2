import type { User } from '../../domain/entities/user.entity';
import type { UserResponse } from '../api/user.response';

export function toUser(dto: UserResponse): User {
  return { id: dto.id, name: dto.name, email: dto.email };
}
