"use client";

import { useState } from "react";
import { api, VerificationResult } from "@/lib/api";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";

export default function VerificationPage() {
  const [systemResult, setSystemResult] = useState<VerificationResult | null>(null);
  const [coursesResult, setCoursesResult] = useState<VerificationResult | null>(null);
  const [recommendationsResult, setRecommendationsResult] = useState<VerificationResult | null>(null);
  const [loading, setLoading] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleVerifySystem = async () => {
    setLoading("system");
    setError(null);
    try {
      const result = await api.verification.system();
      setSystemResult(result);
    } catch (err) {
      setError(`시스템 검증 실패: ${err instanceof Error ? err.message : '알 수 없는 오류'}`);
    } finally {
      setLoading(null);
    }
  };

  const handleVerifyCourses = async () => {
    setLoading("courses");
    setError(null);
    try {
      const result = await api.verification.courses();
      setCoursesResult(result);
    } catch (err) {
      setError(`코스 검증 실패: ${err instanceof Error ? err.message : '알 수 없는 오류'}`);
    } finally {
      setLoading(null);
    }
  };

  const handleVerifyRecommendations = async () => {
    setLoading("recommendations");
    setError(null);
    try {
      const result = await api.verification.recommendations();
      setRecommendationsResult(result);
    } catch (err) {
      setError(`추천 검증 실패: ${err instanceof Error ? err.message : '알 수 없는 오류'}`);
    } finally {
      setLoading(null);
    }
  };

  const VerificationResultCard = ({ title, result }: { title: string; result: VerificationResult | null }) => {
    if (!result) return null;

    return (
      <Card className="p-6">
        <h3 className="text-lg font-semibold mb-4">{title}</h3>
        <div className="space-y-2">
          <div className={`inline-flex items-center px-2 py-1 rounded-full text-sm font-medium ${
            result.isValid 
              ? 'bg-green-100 text-green-800' 
              : 'bg-red-100 text-red-800'
          }`}>
            {result.isValid ? '✓ 검증 성공' : '✗ 검증 실패'}
          </div>
          <p className="text-sm text-gray-600">{result.message}</p>
          <div className="grid grid-cols-2 gap-4 mt-4 text-sm">
            <div>
              <span className="font-medium">데이터 해시:</span>
              <p className="font-mono text-xs break-all">{result.dataHash}</p>
            </div>
            <div>
              <span className="font-medium">키 해시:</span>
              <p className="font-mono text-xs break-all">{result.keyHash}</p>
            </div>
          </div>
          {result.dataSummary && (
            <div className="mt-4 p-3 bg-gray-50 rounded">
              <h4 className="font-medium mb-2">데이터 요약</h4>
              <div className="grid grid-cols-3 gap-4 text-sm">
                <div>
                  <span className="text-gray-600">코스 수:</span>
                  <p className="font-medium">{result.dataSummary.coursesCount}</p>
                </div>
                <div>
                  <span className="text-gray-600">추천 수:</span>
                  <p className="font-medium">{result.dataSummary.recommendationsCount}</p>
                </div>
                <div>
                  <span className="text-gray-600">지역 수:</span>
                  <p className="font-medium">{result.dataSummary.totalRegions}</p>
                </div>
              </div>
            </div>
          )}
          <p className="text-xs text-gray-500 mt-2">
            검증 시간: {new Date(result.timestamp).toLocaleString('ko-KR')}
          </p>
        </div>
      </Card>
    );
  };

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-3xl font-bold mb-8">데이터 검증</h1>
        
        {error && (
          <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg">
            <p className="text-red-800">{error}</p>
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-8">
          <Button
            onClick={handleVerifySystem}
            disabled={loading === "system"}
            className="w-full"
          >
            {loading === "system" ? "검증 중..." : "전체 시스템 검증"}
          </Button>
          
          <Button
            onClick={handleVerifyCourses}
            disabled={loading === "courses"}
            className="w-full"
            variant="outline"
          >
            {loading === "courses" ? "검증 중..." : "코스 데이터 검증"}
          </Button>
          
          <Button
            onClick={handleVerifyRecommendations}
            disabled={loading === "recommendations"}
            className="w-full"
            variant="outline"
          >
            {loading === "recommendations" ? "검증 중..." : "추천 데이터 검증"}
          </Button>
        </div>

        <div className="space-y-6">
          <VerificationResultCard title="전체 시스템 검증 결과" result={systemResult} />
          <VerificationResultCard title="코스 데이터 검증 결과" result={coursesResult} />
          <VerificationResultCard title="추천 데이터 검증 결과" result={recommendationsResult} />
        </div>

        <div className="mt-8 p-6 bg-blue-50 border border-blue-200 rounded-lg">
          <h3 className="text-lg font-semibold mb-2">검증 정보</h3>
          <p className="text-sm text-blue-800 mb-2">
            이 검증 시스템은 암호화 키 <code className="bg-blue-100 px-1 rounded">e7700255b912ab2fb30829b76dacc8a43fa29ded53e6e17102a3e9b1487b3dfc</code>를 사용하여 데이터의 무결성을 확인합니다.
          </p>
          <p className="text-sm text-blue-700">
            검증은 SHA256 해시 알고리즘을 사용하며, 키와 데이터를 결합하여 고유한 해시값을 생성합니다.
          </p>
        </div>
      </div>
    </div>
  );
}