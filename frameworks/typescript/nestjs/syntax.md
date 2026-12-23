---
title: NestJS Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.nestjs.com/
  - https://docs.nestjs.com/first-steps
  - https://github.com/nestjs/nest/releases
tags: [frameworks, typescript, nestjs, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# NestJS syntax

NestJS is a server-side framework for Node.js built on TypeScript decorators and an Angular-style dependency-injection container. You declare intent with decorators (`@Controller`, `@Get`, `@Injectable`, `@Module`) and Nest wires the rest: routing, DI, pipes, guards, interceptors, and exception filters. The code below is NestJS 11 (2025), which runs on Express 5 by default with a Fastify adapter as an option, and is written in TypeScript; JavaScript works but loses the DI decorator metadata that makes the framework ergonomic.

## Brief history / versions

- **2017** — Kamil Myśliwiec releases NestJS 1, explicitly borrowing Angular's module/DI/decorator architecture for Node.
- **2018–2019** — v5/v6: `@nestjs/schedule`, CQRS, microservices transports, GraphQL; Express 4 under the hood.
- **2020–2022** — v7/v8: Fastify adapter matures, SWC builder, monorepo mode, config module; Node 10→14.
- **2023** — v10: Node 16→20 support, `@nestjs/swagger` improvements, Redis/Prisma/Kafka ecosystem expansions.
- **2024–2025** — v11: Express 5 by default, Node 20+, faster dev builds, `@nestjs/testing` e2e helpers, refined config and validation ergonomics.
- **Today** — the default "batteries-included" backend for teams that want structure and DI in TypeScript; v11 is current.

## Feature overview

**Application structure**
- Modules (`@Module`) with `imports`, `controllers`, `providers`, `exports` — the unit of encapsulation
- Controllers (`@Controller`) with HTTP method decorators; providers/services (`@Injectable`)
- Global, controller-, and route-scoped enhancers: pipes, guards, interceptors, exception filters

**Request pipeline**
- Pipes (`ValidationPipe`, `ParseIntPipe`, custom `PipeTransform`) transform/validate inputs
- Guards (`@UseGuards`) authorize before the handler; interceptors (`@UseInterceptors`) wrap around it (`CallHandler`)
- Exception filters (`@Catch`) shape the error envelope; `HttpException`-family built-in errors

**Cross-cutting concerns**
- Constructor-based DI with module-scoped providers; inject request-scoped providers via `@Inject(REQUEST)`
- `ConfigModule`/`ConfigService` for env vars; dynamic modules (`forRoot`/`forRootAsync`/`register`) for configuration
- `ClassSerializerInterceptor`, `@ApiProperty` (Swagger), `EventEmitter`, `@nestjs/schedule`
- CLI (`nest g resource user`) scaffolds module/controller/service/DTO, with Jest unit + e2e tests

**Deliberately missing**
- No built-in ORM: you pick TypeORM, Prisma, MikroORM, or plain SQL through a repository provider
- No decorator metadata without `experimentalDecorators` + `emitDecoratorMetadata` (or using the SWC/tsc builder)
- No opinion on API style: REST, GraphQL, and microservices are separate `@nestjs/*` packages

## Outline

- Bootstrap and modules
- Controllers and routing
- DI and configuration
- Pipes, guards, interceptors
- Middleware
- Persistence and DTO validation
- Errors and exception filters
- Async, microtasks, and testing
- Unique-syntax / API cheat sheet
- Pitfalls

## Bootstrap and modules

```ts
// src/main.ts — the entrypoint creates the app and applies global enhancers
import { NestFactory } from "@nestjs/core";
import { ValidationPipe } from "@nestjs/common";
import { AppModule } from "./app.module";

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  app.setGlobalPrefix("api/v1");
  app.useGlobalPipes(new ValidationPipe({ whitelist: true, transform: true })); // DTO validation
  await app.listen(3000);
}
void bootstrap();

// src/app.module.ts — every feature is a module; imports are the dependency graph
import { Module } from "@nestjs/common";
import { UsersModule } from "./users/users.module";

@Module({
  imports: [UsersModule],
  controllers: [],
  providers: [],
})
export class AppModule {}
```

## Controllers and routing

```ts
// src/users/users.controller.ts — decorator-routed HTTP endpoints
import { Body, Controller, Get, Param, ParseIntPipe, Post, Query } from "@nestjs/common";
import { UsersService } from "./users.service";
import { CreateUserDto } from "./dto/create-user.dto";

@Controller("users")                         // path prefix: /users
export class UsersController {
  constructor(private readonly users: UsersService) {}  // injected by token = class

  @Get()                                     // GET /users?page=2
  findAll(@Query("page") page = "1") {
    return this.users.findAll(Number(page));
  }

  @Get(":id")                                // GET /users/:id — ParseIntPipe validates + transforms
  findOne(@Param("id", ParseIntPipe) id: number) {
    return this.users.findOne(id);
  }

  @Post()                                    // POST /users; body validated by global ValidationPipe
  create(@Body() dto: CreateUserDto) {
    return this.users.create(dto);
  }
}
```

## DI and configuration

```ts
// src/users/users.service.ts — @Injectable providers are singletons per module container
import { Injectable, NotFoundException } from "@nestjs/common";

@Injectable()
export class UsersService {
  private readonly users = new Map<number, { id: number; name: string }>();

  findAll(page: number) { return [...this.users.values()]; }
  findOne(id: number) {
    const user = this.users.get(id);
    if (!user) throw new NotFoundException(`User ${id} not found`); // → 404 envelope
    return user;
  }
  create(data: { name: string }) {
    const id = this.users.size + 1;
    this.users.set(id, { id, ...data });
    return this.users.get(id);
  }
}

// src/users/users.module.ts — wiring the provider and exporting it to importers
@Module({ controllers: [UsersController], providers: [UsersService], exports: [UsersService] })
export class UsersModule {}

// Configuration: ConfigModule is global, env vars are validated at boot
@Module({
  imports: [ConfigModule.forRoot({ isGlobal: true, validate: validateEnv })],
})
export class AppModule {}
// constructor(private config: ConfigService) {} ... this.config.get<string>("DATABASE_URL")
```

## Pipes, guards, interceptors

```ts
// A guard runs before the handler; return false → 403 Forbidden
import { CanActivate, ExecutionContext, Injectable } from "@nestjs/common";
import { Reflector } from "@nestjs/core";

@Injectable()
export class RolesGuard implements CanActivate {
  constructor(private readonly reflector: Reflector) {}
  canActivate(ctx: ExecutionContext): boolean {
    const roles = this.reflector.get<string[]>("roles", ctx.getHandler()); // set by @Roles()
    if (!roles) return true;
    const req = ctx.switchToHttp().getRequest();
    return roles.includes(req.user?.role);
  }
}

// An interceptor wraps the handler: map the result or measure timing
import { CallHandler, NestInterceptor } from "@nestjs/common";
import { Observable, map, tap } from "rxjs";

@Injectable()
export class EnvelopeInterceptor implements NestInterceptor {
  intercept(_ctx: ExecutionContext, next: CallHandler): Observable<unknown> {
    return next.handle().pipe(map((data) => ({ data })));  // RxJS Observables
  }
}

// src/users/users.controller.ts (excerpt)
@UseGuards(RolesGuard)
@UseInterceptors(EnvelopeInterceptor)
@Controller("users")
export class UsersController {}
```

## Middleware

```ts
// Functional middleware: Express-style, runs before guards/interceptors
import { Injectable, NestMiddleware } from "@nestjs/common";
import type { NextFunction, Request, Response } from "express";

@Injectable()
export class LoggerMiddleware implements NestMiddleware {
  use(req: Request, _res: Response, next: NextFunction) {
    console.log(`${req.method} ${req.originalUrl}`);
    next();
  }
}

// Applied in the module that owns the route prefix
@Module({ controllers: [UsersController], providers: [UsersService] })
export class UsersModule implements NestModule {
  configure(consumer: MiddlewareConsumer) {
    consumer.apply(LoggerMiddleware).forRoutes("users");
  }
}
```

## Persistence and DTO validation

```ts
// src/users/dto/create-user.dto.ts — class-validator decorators + typed fields
import { IsEmail, IsString, MinLength } from "class-validator";

export class CreateUserDto {
  @IsString() @MinLength(2)
  name!: string;

  @IsEmail()
  email!: string;
}

// Prisma as the persistence layer: PrismaService is just an injectable provider
import { Injectable, OnModuleInit } from "@nestjs/common";
import { PrismaClient } from "@prisma/client";

@Injectable()
export class PrismaService extends PrismaClient implements OnModuleInit {
  async onModuleInit() { await this.$connect(); }
}

// users.service.ts
constructor(private readonly prisma: PrismaService) {}
findAll() { return this.prisma.user.findMany(); }  // returns a Promise; Nest awaits it
```

## Errors and exception filters

```ts
// Built-in HttpException family: BadRequestException, UnauthorizedException, NotFoundException ...
throw new NotFoundException("User not found");   // → 404 { statusCode: 404, message, error }

// A filter turns any thrown error into one envelope shape
import { ArgumentsHost, Catch, ExceptionFilter, HttpException } from "@nestjs/common";
import type { Response } from "express";

@Catch()                                        // no argument = catch everything
export class AllExceptionsFilter implements ExceptionFilter {
  catch(err: unknown, host: ArgumentsHost) {
    const res = host.switchToHttp().getResponse<Response>();
    const status = err instanceof HttpException ? err.getStatus() : 500;
    const message = err instanceof Error ? err.message : "Internal server error";
    res.status(status).json({ error: { code: status, message } });
  }
}

// app.useGlobalFilters(new AllExceptionsFilter());  // in main.ts
```

## Async, concurrency, and testing

```ts
// Async handlers: returning a Promise rejects into the exception layer automatically
@Get(":id")
async findOne(@Param("id", ParseIntPipe) id: number) {
  return this.users.findOne(id);                 // no try/catch needed for NotFoundException
}

// Unit test: swap the provider in the testing module
import { Test } from "@nestjs/testing";
import { UsersService } from "./users.service";

describe("UsersService", () => {
  let service: UsersService;
  beforeAll(async () => {
    const mod = await Test.createTestingModule({
      providers: [UsersService, { provide: PrismaService, useValue: { user: { findMany: jest.fn().mockResolvedValue([]) } } }],
    }).compile();
    service = mod.get(UsersService);
  });
  it("lists users", async () => expect(await service.findAll()).toEqual([]));
});

// E2E: boot the real HTTP server via supertest
const app = await NestFactory.create(AppModule);
await app.init();
await request(app.getHttpServer()).post("/users").send({ name: "Ada", email: "a@b.co" }).expect(201);
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Module | `@Module({ imports, controllers, providers, exports })` | DI + encapsulation boundary |
| Controller | `@Controller("users")` | prefix for routes |
| Route | `@Get(":id")`, `@Post()`, `@Patch`, `@Delete` | method + path decorator |
| Param binding | `@Param("id", ParseIntPipe)`, `@Body()`, `@Query()` | pipes transform/validate |
| Provider | `@Injectable()` + constructor injection | token defaults to class |
| Dynamic module | `forRoot()` / `forRootAsync()` / `register()` | config-driven imports |
| Guard | `@UseGuards(RolesGuard)` + `canActivate` | before handler, boolean/throw |
| Interceptor | `intercept(ctx, next: CallHandler)` | RxJS `Observable` wrapper |
| Exception filter | `@Catch()` + `catch(err, host)` | single error envelope |
| Test module | `Test.createTestingModule({ providers }).compile()` | DI-aware unit tests |

## Deliberately missing

- No built-in ORM, query builder, or migration tool — persistence is a provider you write.
- No built-in auth/session layer; `@nestjs/passport` and guards are the building blocks.
- No file-based routing or automatic API docs — Swagger is opt-in via `@nestjs/swagger`.
- No decorator-free "functional" style as a first-class alternative (functional modules exist but are secondary).
- No automatic DTO↔schema generation from TypeScript types alone: you need `class-validator`, `@nestjs/swagger` decorators, or Zod.

## Pitfalls worth internalizing

- **Decorator metadata is fragile** — `emitDecoratorMetadata` + `experimentalDecorators` are required for constructor injection; `import type` erases the class token and breaks DI (`import { UsersService }` matters).
- **ValidationPipe needs DTO classes, not interfaces** — interfaces vanish at runtime; class-validator decorators and `class-transformer` do the work.
- **Request-scoped providers bubble up** — injecting `REQUEST` makes every consumer request-scoped and per-request instantiated; keep it out of hot paths.
- **Circular module imports** — use `forwardRef()`; if you need it often, the module boundaries are wrong.
- **Interceptors use RxJS** — `next.handle()` is an Observable, not a Promise; mixing `await` inside `intercept` is a common bug.
- **The default Express 5 switch in v11** — wildcard route syntax changed (`*splat`), and some Express 4 middleware packages lag behind.
