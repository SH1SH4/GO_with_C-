# ЭТАП 1: Сборка
FROM ubuntu:22.04 AS builder

# Чтобы apt не задавал лишних вопросов
ENV DEBIAN_FRONTEND=noninteractive

# Устанавливаем всё необходимое для компиляции
# Убедись, что это выполняется в builder-стейдже
RUN apt-get update && apt-get install -y \
    build-essential \
    cmake \
    pkg-config \
    libgrpc++-dev \
    libprotobuf-dev \
    protobuf-compiler-grpc \
    protobuf-compiler \
    && rm -rf /var/lib/apt/lists/*
# RUN apk add --no-cache grpc-dev protobuf-dev

WORKDIR /app

# Копируем исходники (включая папку со сгенерированными файлами)
COPY . .

# Собираем проект через CMake
RUN mkdir -p build && cd build && \
    cmake .. -DCMAKE_BUILD_TYPE=Release || (cat CMakeFiles/CMakeError.log && false) && \
    make -j$(nproc)

# ЭТАП 2: Финальный образ (легкий)
FROM ubuntu:22.04

RUN apt-get update && apt-get install -y \
    libgrpc++-dev \
    libprotobuf-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Забираем только готовый бинарник из первого этапа
COPY --from=builder /app/build/my_app ./engine_server

# Открываем порт gRPC
EXPOSE 50051

# Погнали
CMD ["./engine_server"]