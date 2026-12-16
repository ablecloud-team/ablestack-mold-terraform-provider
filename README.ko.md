<!--
Licensed to the Apache Software Foundation (ASF) under one
or more contributor license agreements.  See the NOTICE file
distributed with this work for additional information
regarding copyright ownership.  The ASF licenses this file
to you under the Apache License, Version 2.0 (the
"License"); you may not use this file except in compliance
with the License.  You may obtain a copy of the License at

  http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing,
software distributed under the License is distributed on an
"AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
KIND, either express or implied.  See the License for the
specific language governing permissions and limitations
under the License.

-->
# ABLESTACK Mold Terraform Provider

[공개 Registry](https://registry.terraform.io/providers/ablecloud-team/ablestack/latest)에서 배포한 버전을 확인하세요.
이 브랜치의 가이드와 검증용 예제는 다음 릴리스 후보인 0.2.0을 기준으로 합니다.
이미 설치한 0.1.0에는 새 인증서 옵션이 없습니다.

## 처음 사용할 때

1. 모듈마다 Provider 주소를 `ablecloud-team/ablestack`으로 선언하고 로컬 이름은 `cloudstack`으로 지정합니다.
2. Mold에서 권한이 제한된 테스트 계정의 API 접근을 확인합니다. 런타임에 `CLOUDSTACK_API_URL`, `CLOUDSTACK_API_KEY`, `CLOUDSTACK_SECRET_KEY`를 전달합니다.
3. HTTPS 인증서 검증이 기본으로 활성화됩니다. 사설 CA 환경에서는 관리자가 확인한 PEM 파일 경로를 `CLOUDSTACK_CA_CERT_FILE`로 지정합니다. 0.1.0에서 업그레이드하기 전에 준비하세요.
4. [시작 가이드](docs/guides/getting-started.md)의 Zone 조회로 권한을 검증합니다.
5. [VM 실습](docs/guides/deploying-virtual-machines.md)은 전용 상태에서 수행합니다. 기본적으로 영구 삭제를 요청하지 않습니다.

## 운영 시 주의사항

- Terraform 식별자 `cloudstack_*`는 호환성을 위해 유지합니다. [기존 상태 이전](docs/guides/migration-from-cloudstack.md) 전에는 반드시 백업과 별도 복사본의 plan을 확인합니다.
- 비동기 작업의 기본 제한 시간은 900초입니다. 실패한 작업에서 생성한 VM이 상태 파일에 없을 수 있으므로 재시도 전에 Mold에서 UUID와 작업 이력을 확인합니다.
- 계정 및 인증 정보, Terraform 상태, 저장한 plan, kubeconfig는 저장소에 올리지 마세요.

[전체 문서](docs/index.md) · [인증](docs/guides/authentication.md) · [폐쇄망 설치](docs/guides/air-gapped-installation.md) · [문제 해결](docs/guides/troubleshooting.md)
