package hash

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// HashTestSuite 哈希测试套件
type HashTestSuite struct {
	suite.Suite
	hasher *PasswordHasher
}

func (suite *HashTestSuite) SetupTest() {
	suite.hasher = NewPasswordHasher(nil)
}

func (suite *HashTestSuite) TestHashPassword() {
	password := "testpassword123"

	hash, err := suite.hasher.HashPassword(password)

	suite.NoError(err)
	suite.NotEmpty(hash)
	suite.True(strings.HasPrefix(hash, "$argon2id$"))
}

func (suite *HashTestSuite) TestHashPassword_DifferentPasswords() {
	password1 := "password1"
	password2 := "password2"

	hash1, err1 := suite.hasher.HashPassword(password1)
	hash2, err2 := suite.hasher.HashPassword(password2)

	suite.NoError(err1)
	suite.NoError(err2)
	suite.NotEqual(hash1, hash2)
}

func (suite *HashTestSuite) TestHashPassword_SamePasswordDifferentHashes() {
	password := "testpassword123"

	hash1, err1 := suite.hasher.HashPassword(password)
	hash2, err2 := suite.hasher.HashPassword(password)

	suite.NoError(err1)
	suite.NoError(err2)
	// 由于使用了随机盐，相同密码的哈希应该不同
	suite.NotEqual(hash1, hash2)
}

func (suite *HashTestSuite) TestVerifyPassword_Success() {
	password := "testpassword123"

	hash, err := suite.hasher.HashPassword(password)
	suite.NoError(err)

	valid, err := suite.hasher.VerifyPassword(password, hash)

	suite.NoError(err)
	suite.True(valid)
}

func (suite *HashTestSuite) TestVerifyPassword_WrongPassword() {
	password := "testpassword123"
	wrongPassword := "wrongpassword"

	hash, err := suite.hasher.HashPassword(password)
	suite.NoError(err)

	valid, err := suite.hasher.VerifyPassword(wrongPassword, hash)

	suite.NoError(err)
	suite.False(valid)
}

func (suite *HashTestSuite) TestVerifyPassword_InvalidHash() {
	password := "testpassword123"
	invalidHash := "invalid-hash-format"

	valid, err := suite.hasher.VerifyPassword(password, invalidHash)

	suite.Error(err)
	suite.False(valid)
	suite.Contains(err.Error(), "failed to decode hash")
}

func (suite *HashTestSuite) TestVerifyPassword_EmptyPassword() {
	password := ""

	hash, err := suite.hasher.HashPassword(password)
	suite.NoError(err)

	valid, err := suite.hasher.VerifyPassword(password, hash)

	suite.NoError(err)
	suite.True(valid)
}

func (suite *HashTestSuite) TestVerifyPassword_LongPassword() {
	// 测试长密�?
	password := strings.Repeat("a", 1000)

	hash, err := suite.hasher.HashPassword(password)
	suite.NoError(err)

	valid, err := suite.hasher.VerifyPassword(password, hash)

	suite.NoError(err)
	suite.True(valid)
}

func (suite *HashTestSuite) TestDecodeHash_ValidHash() {
	password := "testpassword123"
	hash, err := suite.hasher.HashPassword(password)
	suite.NoError(err)

	config, salt, hashBytes, err := suite.hasher.decodeHash(hash)

	suite.NoError(err)
	suite.NotNil(config)
	suite.NotEmpty(salt)
	suite.NotEmpty(hashBytes)
	suite.Equal(DefaultHashConfig.Memory, config.Memory)
	suite.Equal(DefaultHashConfig.Iterations, config.Iterations)
	suite.Equal(DefaultHashConfig.Parallelism, config.Parallelism)
}

func (suite *HashTestSuite) TestDecodeHash_InvalidFormat() {
	invalidHash := "invalid$format"

	config, salt, hashBytes, err := suite.hasher.decodeHash(invalidHash)

	suite.Error(err)
	suite.Nil(config)
	suite.Nil(salt)
	suite.Nil(hashBytes)
	suite.Contains(err.Error(), "invalid hash format")
}

func (suite *HashTestSuite) TestDecodeHash_UnsupportedAlgorithm() {
	invalidHash := "$bcrypt$v=19$m=65536,t=3,p=2$salt$hash"

	config, salt, hashBytes, err := suite.hasher.decodeHash(invalidHash)

	suite.Error(err)
	suite.Nil(config)
	suite.Nil(salt)
	suite.Nil(hashBytes)
	suite.Contains(err.Error(), "unsupported hash algorithm")
}

func (suite *HashTestSuite) TestCustomConfig() {
	customConfig := &HashConfig{
		Memory:      32 * 1024, // 32 MB
		Iterations:  2,
		Parallelism: 1,
		SaltLength:  8,
		KeyLength:   16,
	}

	hasher := NewPasswordHasher(customConfig)
	password := "testpassword123"

	hash, err := hasher.HashPassword(password)
	suite.NoError(err)

	valid, err := hasher.VerifyPassword(password, hash)
	suite.NoError(err)
	suite.True(valid)

	// 验证配置是否正确应用
	config, _, _, err := hasher.decodeHash(hash)
	suite.NoError(err)
	suite.Equal(customConfig.Memory, config.Memory)
	suite.Equal(customConfig.Iterations, config.Iterations)
	suite.Equal(customConfig.Parallelism, config.Parallelism)
}

// 运行测试套件
func TestHashTestSuite(t *testing.T) {
	suite.Run(t, new(HashTestSuite))
}

// 单元测试
func TestNewPasswordHasher(t *testing.T) {
	// 测试默认配置
	hasher := NewPasswordHasher(nil)
	assert.NotNil(t, hasher)
	assert.Equal(t, DefaultHashConfig, hasher.config)

	// 测试自定义配�?
	customConfig := &HashConfig{Memory: 1024}
	hasher = NewPasswordHasher(customConfig)
	assert.NotNil(t, hasher)
	assert.Equal(t, customConfig, hasher.config)
}

func TestDefaultHasher(t *testing.T) {
	password := "testpassword123"

	// 测试默认哈希�?
	hash, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)

	valid, err := VerifyPassword(password, hash)
	assert.NoError(t, err)
	assert.True(t, valid)

	// 测试错误密码
	valid, err = VerifyPassword("wrongpassword", hash)
	assert.NoError(t, err)
	assert.False(t, valid)
}

// 基准测试
func BenchmarkPasswordHasher_HashPassword(b *testing.B) {
	hasher := NewPasswordHasher(nil)
	password := "testpassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hasher.HashPassword(password)
	}
}

func BenchmarkPasswordHasher_VerifyPassword(b *testing.B) {
	hasher := NewPasswordHasher(nil)
	password := "testpassword123"
	hash, _ := hasher.HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hasher.VerifyPassword(password, hash)
	}
}

func BenchmarkDefaultHasher_HashPassword(b *testing.B) {
	password := "testpassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		HashPassword(password)
	}
}

func BenchmarkDefaultHasher_VerifyPassword(b *testing.B) {
	password := "testpassword123"
	hash, _ := HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		VerifyPassword(password, hash)
	}
}

// 安全性测�?
func TestPasswordSecurity(t *testing.T) {
	hasher := NewPasswordHasher(nil)

	// 测试常见密码
	commonPasswords := []string{
		"password",
		"123456",
		"password123",
		"admin",
		"qwerty",
		"letmein",
	}

	hashes := make([]string, len(commonPasswords))
	for i, password := range commonPasswords {
		hash, err := hasher.HashPassword(password)
		assert.NoError(t, err)
		hashes[i] = hash
	}

	// 验证所有哈希都不相同（即使是相同的密码也应该产生不同的哈希�?
	for i := 0; i < len(hashes); i++ {
		for j := i + 1; j < len(hashes); j++ {
			assert.NotEqual(t, hashes[i], hashes[j], "Hashes should be unique due to random salt")
		}
	}

	// 验证每个密码都能正确验证
	for i, password := range commonPasswords {
		valid, err := hasher.VerifyPassword(password, hashes[i])
		assert.NoError(t, err)
		assert.True(t, valid, "Password should verify correctly")
	}
}

