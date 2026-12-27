package config

import "context"

// StoreParams 描述从 Store 读取一条配置并解析所需参数。
type StoreParams struct {
	// Key 是传给配置存储的业务键。
	Key Key
	// AppSecret 当读取到密文配置项时用于解码。
	AppSecret []byte
	// Codec 用于配置内容的结构化编解码，未设置时默认使用 JSON。
	Codec Codec
	// Encryptor 用于密文配置的加解密。
	Encryptor Encryptor
	// Compressor 用于配置内容的压缩与解压。
	Compressor Compressor
}

// LoadStoreConfig 从 Store 读取当前配置并解析为目标类型 T。
// 读取或解析失败时返回零值，避免调用方使用部分解码的配置。
func LoadStoreConfig[T any](ctx context.Context, store Store, params StoreParams) (T, error) {
	var target T
	var zero T

	if store == nil {
		return zero, ErrStoreIsNil
	}

	// 从 Store 读取配置
	raw, err := store.Get(ctx, params.Key)
	if err != nil {
		return zero, err
	}

	if err = UnmarshalPayload(string(raw.Content), raw.Encrypted, params.AppSecret, &target, params.Compressor, params.Encryptor, params.Codec); err != nil {
		return zero, err
	}

	return target, nil
}
