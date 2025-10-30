# 1) 重新生成补全脚本（保证和当前 todo 二进制匹配）
mkdir -p ~/.zsh/completions
todo completion zsh > ~/.zsh/completions/_todo

# 2) 确保补全目录在 fpath 里，并强制刷新补全系统
print -l $fpath | grep -q "$HOME/.zsh/completions" || fpath=(~/.zsh/completions $fpath)
autoload -U compinit && compinit -u

# 3) 明确把函数和命令绑定起来（有些环境里需要手动触发一次）
autoload -Uz _todo 2>/dev/null || true
compdef _todo todo

# 4) 自检
whence -w _todo
