#ifndef DISPATCH_REGISTRY_H
#define DISPATCH_REGISTRY_H

#include "dispatch/metadata.h"
#include <map>
#include <optional>
#include <ostream>
#include <string>
#include <vector>

namespace dispatch {

std::vector<Command> generatedCommands();

class Registry {
public:
    Registry();

    int run(int argc, char *argv[]);
    std::optional<int> runByBinary(const std::string &binary, int argc, char *argv[]);

    const std::vector<Command> &commands() const { return commands_; }

    std::vector<const Command *> sortedKeys(bool includeAll) const;
    std::vector<const Command *> sortedGroupKeys(const std::string &group, bool includeAll) const;

    void showMainHelp() const;
    void showCommands(bool includeAll) const;
    void showCommandsUsage(std::ostream &out) const;
    void showCommandsMarkdown(bool includeAll) const;
    int showCommandsCheck() const;
    void showGroupHelp(const std::string &group, bool includeAll) const;
    bool showPrefixHelp(const std::string &prefix) const;
    void showCommandHelp(const Command *command) const;
    void showCommandsJSON(bool includeAll) const;
    void showCommandJSON(const Command *command) const;

private:
    void registerCommand(const Command *command);
    void registerRoute(const std::string &route, const Command *command, bool isAlias);
    const Command *resolveDirect(const std::vector<std::string> &args, int *consumed) const;
    const Command *resolveRoute(const std::vector<std::string> &args, int *consumed) const;
    bool groupExists(const std::string &group) const;
    bool groupHasChildCommands(const std::string &group) const;
    bool groupHasBinaryCommands(const std::string &group) const;
    int dispatchFastOrHelp(const std::vector<std::string> &args, int argc, char *argv[]) const;
    int dispatchOrHelp(const std::vector<std::string> &args, int argc, char *argv[]) const;
    int parseCommandsArgs(const std::vector<std::string> &args) const;
    std::string suggestCommand(const std::string &first) const;

    std::vector<Command> commands_;
    std::map<std::string, const Command *> byKey_;
    std::map<std::string, const Command *> byBinary_;
    std::map<std::string, const Command *> routeToKey_;
    std::map<std::string, bool> routeIsAlias_;
    std::vector<std::string> collisions_;
    std::map<std::string, std::string> groupDescriptions_;
};

Registry &defaultRegistry();

}

#endif // DISPATCH_REGISTRY_H
