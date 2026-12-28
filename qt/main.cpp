#include "dispatch/registry.h"
#include <string>

namespace {

std::string baseName(const char *path) {
    const std::string value(path);
    const std::size_t slash = value.find_last_of('/');
    return slash == std::string::npos ? value : value.substr(slash + 1);
}

}

int main(int argc, char *argv[]) {
    const std::string binary = baseName(argv[0]);
    if (binary != "hoopoo-qt") {
        if (const std::optional<int> code = dispatch::defaultRegistry().runByBinary(binary, argc - 1, argv + 1)) {
            return *code;
        }
    }
    return dispatch::defaultRegistry().run(argc - 1, argv + 1);
}
