const path = require('path');
const HtmlWebpackPlugin = require('html-webpack-plugin');

module.exports = {
    mode: 'development',  // 添加：明确指定开发模式
    entry: './src/app.ts',
    output: {
        filename: 'bundle.js',
        path: path.resolve(__dirname, 'dist'),
        clean: true
    },
    resolve: {
        extensions: ['.ts', '.js']
    },
    module: {
        rules: [
            {
                test: /\.ts$/,
                use: 'ts-loader',
                exclude: /node_modules/
            },
            {
                test: /\.css$/,
                use: ['style-loader', 'css-loader']
            }
        ]
    },
    plugins: [
        new HtmlWebpackPlugin({
            template: './public/index.html',
            filename: 'index.html'
        })
    ],
    devServer: {
        static: './dist',
        port: 3000,
        hot: true,
        proxy: {
            '/api': {
                target: 'http://localhost:8080',
                changeOrigin: true
            }
        },
        historyApiFallback: true,
        // 添加以下配置加快热更新
        client: {
            overlay: true,
            progress: true,  // 显示编译进度
        },
        devMiddleware: {
            stats: 'minimal',  // 减少输出信息
        }
    },
    // 添加以下配置加快编译速度
    cache: {
        type: 'filesystem',  // 使用文件系统缓存
    },
    devtool: 'eval-source-map',  // 更快的地图映射
    stats: 'minimal',  // 减少控制台输出
    infrastructureLogging: {
        level: 'warn',  // 减少日志输出
    }
};