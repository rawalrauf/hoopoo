#include "dispatch/registry.h"
#include <algorithm>
#include <iostream>

namespace dispatch {

namespace {

std::string joinPrefix(const std::vector<std::string> &args, int count, const std::string &separator) {
    std::string joined;
    for (int i = 0; i < count; ++i) {
        if (i > 0) {
            joined += separator;
        }
        joined += args[i];
    }
    return joined;
}

std::vector<std::string> collectArgs(int argc, char *argv[]) {
    std::vector<std::string> args;
    for (int i = 0; i < argc; ++i) {
        args.emplace_back(argv[i]);
    }
    return args;
}

bool containsJSONFlag(const std::vector<std::string> &args) {
    std::string joined = " ";
    for (const std::string &arg : args) {
        joined += arg + " ";
    }
    return joined.find(" --json ") != std::string::npos;
}

}

Registry::Registry() {
    groupDescriptions_ = {
        {"switch", "Switch desktop appearance"},
    };
    commands_ = generatedCommands();
    for (std::size_t i = 0; i < commands_.size(); ++i) {
        registerCommand(&commands_[i]);
    }
}

Registry &defaultRegistry() {
    static Registry registry;
    return registry;
}

void Registry::registerCommand(const Command *command) {
    const Spec &spec = command->spec;
    byKey_[spec.key] = command;
    byBinary_[spec.key] = command;
    registerRoute(spec.route, command, false);
    registerRoute(spec.fallbackRoute, command, false);
    for (const std::string &alias : spec.aliasRoutes) {
        registerRoute(alias, command, true);
    }
}

void Registry::registerRoute(const std::string &route, const Command *command, bool isAlias) {
    if (route.empty() || command->spec.key.empty()) {
        return;
    }
    const auto existing = routeToKey_.find(route);
    if (existing != routeToKey_.end() && existing->second->spec.key != command->spec.key) {
        collisions_.push_back(route + " -> " + existing->second->spec.key + " conflicts with " + command->spec.key);
        return;
    }
    routeToKey_[route] = command;
    if (isAlias) {
        routeIsAlias_[route] = true;
    }
}

std::optional<int> Registry::runByBinary(const std::string &binary, int argc, char *argv[]) {
    const auto it = byBinary_.find(binary);
    if (it == byBinary_.end()) {
        return std::nullopt;
    }
    return it->second->handler(argc, argv);
}

int Registry::run(int argc, char *argv[]) {
    const std::vector<std::string> args = collectArgs(argc, argv);
    if (args.empty()) {
        showMainHelp();
        return 0;
    }

    const std::string &first = args[0];
    if (first == "--help" || first == "-h") {
        showMainHelp();
        return 0;
    }
    if (first == "commands") {
        return parseCommandsArgs(args);
    }
    return dispatchFastOrHelp(args, argc, argv);
}

const Command *Registry::resolveDirect(const std::vector<std::string> &args, int *consumed) const {
    for (int count = static_cast<int>(args.size()); count >= 1; --count) {
        const std::string binary = "hoopoo-qt-" + joinPrefix(args, count, "-");
        const auto it = byBinary_.find(binary);
        if (it != byBinary_.end()) {
            *consumed = count;
            return it->second;
        }
    }
    return nullptr;
}

const Command *Registry::resolveRoute(const std::vector<std::string> &args, int *consumed) const {
    for (int count = static_cast<int>(args.size()); count >= 1; --count) {
        const std::string route = "hoopoo-qt " + joinPrefix(args, count, " ");
        const auto it = routeToKey_.find(route);
        if (it != routeToKey_.end()) {
            *consumed = count;
            return it->second;
        }
    }
    return nullptr;
}

bool Registry::groupExists(const std::string &group) const {
    for (const Command &command : commands_) {
        if (command.spec.group == group && !command.spec.name.empty()) {
            return true;
        }
    }
    return false;
}

bool Registry::groupHasChildCommands(const std::string &group) const {
    const std::string prefix = "hoopoo-qt-" + group + "-";
    for (const Command &command : commands_) {
        if (command.spec.key.rfind(prefix, 0) == 0) {
            return true;
        }
    }
    return false;
}

bool Registry::groupHasBinaryCommands(const std::string &group) const {
    if (byBinary_.count("hoopoo-qt-" + group) > 0) {
        return true;
    }
    return groupHasChildCommands(group);
}

int Registry::dispatchFastOrHelp(const std::vector<std::string> &args, int argc, char *argv[]) const {
    int consumed = 0;
    if (const Command *command = resolveDirect(args, &consumed)) {
        const std::vector<std::string> remaining(args.begin() + consumed, args.end());

        if (!remaining.empty() && (remaining[0] == "--help" || remaining[0] == "-h")) {
            if (containsJSONFlag(remaining)) {
                showCommandJSON(command);
            } else {
                showCommandHelp(command);
            }
            return 0;
        }

        if (remaining.empty() && requiresArgs(command->spec)) {
            if (consumed == 1 && groupHasChildCommands(args[0])) {
                showGroupHelp(args[0], false);
            } else {
                showCommandHelp(command);
            }
            return 0;
        }

        return command->handler(argc - consumed, argv + consumed);
    }

    if (args.size() == 1 && groupHasBinaryCommands(args[0])) {
        showGroupHelp(args[0], false);
        return 0;
    }

    if (args.size() >= 2 && (args[1] == "--help" || args[1] == "-h") && groupHasBinaryCommands(args[0])) {
        showGroupHelp(args[0], false);
        return 0;
    }

    return dispatchOrHelp(args, argc, argv);
}

int Registry::dispatchOrHelp(const std::vector<std::string> &args, int argc, char *argv[]) const {
    int consumed = 0;
    if (const Command *command = resolveRoute(args, &consumed)) {
        const std::vector<std::string> remaining(args.begin() + consumed, args.end());

        if (!remaining.empty() && (remaining[0] == "--help" || remaining[0] == "-h")) {
            if (containsJSONFlag(remaining)) {
                showCommandJSON(command);
            } else {
                showCommandHelp(command);
            }
            return 0;
        }

        if (remaining.empty() && requiresArgs(command->spec)) {
            if (consumed == 1 && groupExists(args[0])) {
                showGroupHelp(args[0], false);
            } else {
                showCommandHelp(command);
            }
            return 0;
        }

        return command->handler(argc - consumed, argv + consumed);
    }

    if (args.size() == 1 && groupExists(args[0])) {
        showGroupHelp(args[0], false);
        return 0;
    }

    if (args.size() >= 2 && (args[1] == "--help" || args[1] == "-h") && groupExists(args[0])) {
        showGroupHelp(args[0], false);
        return 0;
    }

    if (showPrefixHelp("hoopoo-qt " + joinPrefix(args, static_cast<int>(args.size()), " "))) {
        return 0;
    }

    std::cerr << "Unknown Hoopoo Qt command: hoopoo-qt "
              << joinPrefix(args, static_cast<int>(args.size()), " ") << "\n";
    const std::string suggestion = suggestCommand(args[0]);
    if (!suggestion.empty()) {
        std::cerr << "Did you mean: hoopoo-qt " << suggestion << " ?\n";
    }
    std::cerr << "Run 'hoopoo-qt commands --all' to discover available commands.\n";
    return 127;
}

std::string Registry::suggestCommand(const std::string &first) const {
    for (const auto &entry : routeToKey_) {
        const std::string &route = entry.first;
        const std::string prefix = "hoopoo-qt ";
        if (route.rfind(prefix, 0) != 0) {
            continue;
        }
        const std::string candidate = route.substr(prefix.size());
        if (candidate.rfind(first, 0) != 0) {
            continue;
        }
        const std::size_t space = candidate.find(' ');
        return space == std::string::npos ? candidate : candidate.substr(0, space);
    }
    return "";
}

std::vector<const Command *> Registry::sortedKeys(bool includeAll) const {
    struct Row {
        std::string route;
        std::string key;
        const Command *command;
    };
    std::vector<Row> rows;
    rows.reserve(commands_.size());
    for (const Command &command : commands_) {
        if (!includeAll && command.spec.hidden) {
            continue;
        }
        rows.push_back({command.spec.route, command.spec.key, &command});
    }
    std::stable_sort(rows.begin(), rows.end(), [](const Row &a, const Row &b) {
        if (a.route != b.route) {
            return a.route < b.route;
        }
        return a.key < b.key;
    });
    std::vector<const Command *> result;
    result.reserve(rows.size());
    for (const Row &row : rows) {
        result.push_back(row.command);
    }
    return result;
}

std::vector<const Command *> Registry::sortedGroupKeys(const std::string &group, bool includeAll) const {
    struct Row {
        std::string route;
        std::string key;
        const Command *command;
    };
    std::vector<Row> rows;
    rows.reserve(commands_.size());
    for (const Command &command : commands_) {
        if (!includeAll && command.spec.hidden) {
            continue;
        }
        if (command.spec.group != group && fallbackGroupFor(command.spec) != group) {
            continue;
        }
        rows.push_back({routeForGroup(command.spec, group), command.spec.key, &command});
    }
    std::stable_sort(rows.begin(), rows.end(), [](const Row &a, const Row &b) {
        if (a.route != b.route) {
            return a.route < b.route;
        }
        return a.key < b.key;
    });
    std::vector<const Command *> result;
    result.reserve(rows.size());
    for (const Row &row : rows) {
        result.push_back(row.command);
    }
    return result;
}

int Registry::parseCommandsArgs(const std::vector<std::string> &args) const {
    bool includeAll = false;
    bool jsonOutput = false;
    bool markdown = false;
    bool check = false;

    for (std::size_t i = 1; i < args.size(); ++i) {
        const std::string &arg = args[i];
        if (arg == "--all") {
            includeAll = true;
        } else if (arg == "--json") {
            jsonOutput = true;
        } else if (arg == "--markdown") {
            markdown = true;
        } else if (arg == "--check") {
            check = true;
        } else if (arg == "--help" || arg == "-h") {
            showCommandsUsage(std::cout);
            return 0;
        } else {
            std::cerr << "Unknown option for hoopoo-qt commands: " << arg << "\n";
            showCommandsUsage(std::cerr);
            return 2;
        }
    }

    if (check) {
        return showCommandsCheck();
    }
    if (jsonOutput) {
        showCommandsJSON(includeAll);
        return 0;
    }
    if (markdown) {
        showCommandsMarkdown(includeAll);
        return 0;
    }
    showCommands(includeAll);
    return 0;
}

}
