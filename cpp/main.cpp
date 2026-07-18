#include <iostream>
#include <memory>
#include <string>

#include "test.pb.h"
#include "test.grpc.pb.h"
#include <grpcpp/grpcpp.h>
#include <grpcpp/health_check_service_interface.h>
#include <grpcpp/ext/proto_server_reflection_plugin.h>
#include <google/protobuf/empty.pb.h>

using grpc::Server;
using grpc::ServerBuilder;
using grpc::ServerContext;
using grpc::Status;
using api::EngineService;
using api::ActionRequest;
using api::ActionResponse;
using namespace api;

// Логика сервиса
class EngineServiceImpl final : public EngineService::Service {
    Status ExecuteAction(ServerContext* context, const ActionRequest* request,
                         ActionResponse* response) override {
        
        std::string payload = request->payload();
        std::cout << "Получен запрос от Go: " << payload << std::endl;

        if (payload == "status") {
            response->set_result("C++ Engine: OK (Active)");
        } else {
            response->set_result("C++ обработал данные: " + payload + " и вернул успех!");
        }
        
        response->set_success(true);
        return Status::OK;
    }

    Status GetStatus(ServerContext* context, const google::protobuf::Empty* request, StatusResponse* response) override {
        response->set_message("C++ Engine: OK (Active)");
        return Status::OK;
    }
};

void RunServer() {
    std::string server_address("0.0.0.0:50051");
    EngineServiceImpl service;

    ServerBuilder builder;
    // Слушаем порт без шифрования (insecure)
    builder.AddListeningPort(server_address, grpc::InsecureServerCredentials());
    builder.RegisterService(&service);

    std::unique_ptr<Server> server(builder.BuildAndStart());
    std::cout << "C++ Engine запущен на " << server_address << std::endl;
    server->Wait();
}

int main() {
    RunServer();
    return 0;
}