import {
  IsEmail,
  IsString,
  MaxLength,
  MinLength,
} from 'class-validator';

export class UsernameSignInDto {
  @IsString()
  @MinLength(3)
  @MaxLength(320)
  username!: string;

  @IsString()
  @MinLength(1)
  @MaxLength(256)
  password!: string;
}

export class UsernameSignUpDto {
  @IsString()
  @MinLength(3)
  @MaxLength(32)
  username!: string;

  @IsEmail()
  @MaxLength(320)
  email!: string;

  @IsString()
  @MinLength(8)
  @MaxLength(256)
  password!: string;

  @IsString()
  @MinLength(1)
  @MaxLength(200)
  fullName!: string;

  @IsString()
  @MinLength(10)
  @MaxLength(15)
  phone!: string;
}

export class UsernameAvailabilityDto {
  @IsString()
  @MinLength(3)
  @MaxLength(32)
  username!: string;
}

export class UsernamePasswordResetDto {
  @IsString()
  @MinLength(3)
  @MaxLength(320)
  username!: string;
}

export class ResetPasswordDto {
  @IsEmail()
  @MaxLength(320)
  email!: string;

  @IsString()
  @MinLength(1)
  @MaxLength(500)
  token!: string;

  @IsString()
  @MinLength(8)
  @MaxLength(256)
  newPassword!: string;

  @IsString()
  @MinLength(8)
  @MaxLength(256)
  confirmPassword!: string;
}
