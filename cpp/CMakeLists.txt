cmake_minimum_required(VERSION 3.15)
project(EngineServer)

find_package(Threads REQUIRED)
find_package(PkgConfig REQUIRED)

pkg_check_modules(GRPC REQUIRED grpc++)
pkg_check_modules(PROTOBUF REQUIRED protobuf)

# Находим полные пути к бинарникам
find_program(GRPC_CPP_PLUGIN_EXECUTABLE NAMES grpc_cpp_plugin)
find_program(PROTOC_EXECUTABLE NAMES protoc)

set(PROTO_BINARY_DIR "${CMAKE_CURRENT_BINARY_DIR}/generated")
file(MAKE_DIRECTORY ${PROTO_BINARY_DIR})

set(PROTO_SRCS 
    "${PROTO_BINARY_DIR}/test.pb.cc" 
    "${PROTO_BINARY_DIR}/test.grpc.pb.cc"
)
set(PROTO_HDRS 
    "${PROTO_BINARY_DIR}/test.pb.h" 
    "${PROTO_BINARY_DIR}/test.grpc.pb.h"
)

add_custom_command(
    OUTPUT ${PROTO_SRCS} ${PROTO_HDRS}
    COMMAND ${PROTOC_EXECUTABLE}
    ARGS --cpp_out "${PROTO_BINARY_DIR}"
         --grpc_out "${PROTO_BINARY_DIR}"
         # ВАЖНО: используем абсолютный путь к плагину
         --plugin=protoc-gen-grpc=${GRPC_CPP_PLUGIN_EXECUTABLE}
         -I "${CMAKE_CURRENT_SOURCE_DIR}/engine-cpp"
         "${CMAKE_CURRENT_SOURCE_DIR}/engine-cpp/test.proto"
    DEPENDS "${CMAKE_CURRENT_SOURCE_DIR}/engine-cpp/test.proto"
    VERBATIM
)

add_executable(my_app main.cpp ${PROTO_SRCS} ${PROTO_HDRS})

target_include_directories(my_app PRIVATE 
    ${GRPC_INCLUDE_DIRS} 
    ${PROTOBUF_INCLUDE_DIRS}
    "${PROTO_BINARY_DIR}"
)

target_link_libraries(my_app PRIVATE 
    ${GRPC_LIBRARIES} 
    ${PROTOBUF_LIBRARIES}
    Threads::Threads
)