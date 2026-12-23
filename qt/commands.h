#ifndef COMMANDS_H
#define COMMANDS_H

// Command structure for the dispatcher
struct Command {
  const char* name;
  int (*handler)(int argc, char* argv[]);
  const char* description;
};

// Command handlers (implemented in their respective directories)
extern int runConfirmDialog(int argc, char* argv[]);
extern int runWebcam(int argc, char* argv[]);
extern int runHibernation(int argc, char* argv[]);
extern int runSwitchBg(int argc, char* argv[]);
extern int runSwitchTheme(int argc, char* argv[]);
extern int runSwitchUnlock(int argc, char* argv[]);

// Command table (defined in commands.cpp)
extern const Command COMMANDS[];

#endif // COMMANDS_H
