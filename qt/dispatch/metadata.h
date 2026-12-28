#ifndef DISPATCH_METADATA_H
#define DISPATCH_METADATA_H

#include <string>
#include <vector>

namespace dispatch {

using Handler = int (*)(int argc, char *argv[]);

struct Spec {
    std::string key;
    std::string group;
    std::string name;
    std::string summary;
    std::string args;
    std::string examples;
    std::string aliases;
    bool requiresSudo = false;
    bool hidden = false;
    bool hasSummary = false;
    std::vector<std::string> metadataErrors;
    std::string route;
    std::string fallbackRoute;
    std::string usage;
    std::vector<std::string> aliasRoutes;
};

struct Command {
    Spec spec;
    Handler handler = nullptr;
};

inline std::string fallbackGroupFor(const Spec &spec) {
    const std::string prefix = "hoopoo-qt ";
    std::string fallback = spec.fallbackRoute;
    if (fallback.rfind(prefix, 0) == 0) {
        fallback = fallback.substr(prefix.size());
    }
    const std::size_t space = fallback.find(' ');
    return space == std::string::npos ? fallback : fallback.substr(0, space);
}

inline std::string routeForGroup(const Spec &spec, const std::string &group) {
    if (fallbackGroupFor(spec) == group && spec.group != group) {
        return spec.fallbackRoute;
    }
    return spec.route;
}

inline std::string usageForGroup(const Spec &spec, const std::string &group) {
    std::string route = routeForGroup(spec, group);
    if (!spec.args.empty()) {
        route += " " + spec.args;
    }
    return route;
}

inline bool requiresArgs(const Spec &spec) {
    std::string required;
    bool inBracket = false;
    for (char ch : spec.args) {
        if (ch == '[') {
            inBracket = true;
        } else if (ch == ']' && inBracket) {
            inBracket = false;
        } else if (!inBracket && ch != ' ') {
            required.push_back(ch);
        }
    }
    return !required.empty();
}

}

#endif // DISPATCH_METADATA_H
