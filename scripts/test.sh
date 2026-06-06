#!/bin/zsh
# Author: wxnacy(wxnacy@gmail.com)
# Description:


SECONDS=0  # 重置 SECONDS 变量
for ((i = 0; i < 10; i++)); do
    # zinfo "hello wxnacy"
    gum log --time rfc822 --level error "Unable to create file."
done

elapsed_time=$SECONDS
echo "Elapsed Time: $elapsed_time seconds"

