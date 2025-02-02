# practice_cicd
CI/CD練習用

# github cli

```sh
# install
brew install gh
# login
gh auth login
```

# ローカル環境構築

``` zsh
# コンテナ起動
make start
# コンテナ停止
make stop
# コンテナ削除
make clean
# ユニットテスト実行(カバレッジ計測)
make utest
# メソッド仕様公開(GoDoc)
make doc
```