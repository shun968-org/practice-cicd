#!/bin/bash

set -e

ENVIRONMENT=$1
VERSION=$2

if [ -z "$ENVIRONMENT" ]; then
    echo "Usage: $0 <environment> [version]"
    exit 1
fi

echo "Deploying to $ENVIRONMENT environment..."

case $ENVIRONMENT in
    "development")
        echo "Deploying to development..."
        # 開発環境のデプロイ処理
        ;;
    "staging")
        echo "Deploying to staging..."
        # ステージング環境のデプロイ処理
        docker build -t practice-cicd:staging .
        docker run -d --name practice-cicd-staging practice-cicd:staging
        ;;
    "production")
        echo "Deploying to production..."
        # 本番環境のデプロイ処理
        docker build -t practice-cicd:production .
        docker run -d --name practice-cicd-production practice-cicd:production
        ;;
    *)
        echo "Unknown environment: $ENVIRONMENT"
        exit 1
        ;;
esac

echo "Deployment to $ENVIRONMENT completed successfully!"
